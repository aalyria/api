// Copyright (c) Aalyria Technologies, Inc., and its affiliates.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"expvar"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jonboulle/clockwork"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	schedpb "aalyria.com/spacetime/api/scheduling/v1alpha"
)

// TestReconnectResumesScheduling drops an agent's scheduling stream while an
// entry is pending, then checks that the agent starts a new schedule and enacts
// only what the controller sends for it.
func TestReconnectResumesScheduling(t *testing.T) {
	t.Parallel()

	const nodeID = "node-a"
	ctx, cancel := context.WithTimeout(baseContext(t), 30*time.Second)
	defer cancel()

	start := time.Now()
	clock := clockwork.NewFakeClockAt(start)
	frontend := &tokenCheckingFrontend{
		resets:  make(chan resetCall, 100),
		streams: make(chan *frontendStream, 100),
	}
	driver := &recordingDriver{dispatched: make(chan string, 100)}
	agent := newAgent(t, WithClock(clock), WithNode(nodeID,
		WithEnactmentDriver(frontend.start(ctx, t), driver, grpc.WithTransportCredentials(insecure.NewCredentials()))))

	agentDone := make(chan error, 1)
	go func() { agentDone <- agent.Run(ctx) }()
	stopAgent := sync.OnceValue(func() error {
		cancel()
		return <-agentDone
	})
	t.Cleanup(func() { checkErrIsDueToCanceledContext(t, stopAgent()) })

	firstReset := await(ctx, t, "the first Reset", frontend.resets)
	if firstReset.err != nil {
		t.Fatalf("first Reset was refused: %v", firstReset.err)
	}
	firstStream := await(ctx, t, "the first Hello", frontend.streams)
	firstStream.sendRoute(t, firstReset.token, 1, "first-schedule-route", start.Add(time.Hour))
	firstStream.drop <- status.Error(codes.Unavailable, "stream dropped")

	// The agent waits on the fake clock before it retries. The steps are small
	// enough that no schedule entry falls due.
	var secondReset resetCall
	for waiting := true; waiting; {
		select {
		case secondReset = <-frontend.resets:
			waiting = false
		case <-time.After(10 * time.Millisecond):
			clock.Advance(time.Second)
		case <-ctx.Done():
			t.Fatal("timed out waiting for the agent to reconnect")
		}
	}
	if secondReset.err != nil {
		t.Fatalf("Reset after the stream dropped was refused: %v", secondReset.err)
	}
	secondStream := await(ctx, t, "the second Hello", frontend.streams)
	if secondStream.agentID != nodeID {
		t.Errorf("second Hello has agent ID %q, want %q", secondStream.agentID, nodeID)
	}

	// A controller describes the whole schedule again after a Reset, under new
	// entry IDs and with sequence numbers that start from 1.
	secondStream.sendRoute(t, secondReset.token, 1, "second-schedule-route", start.Add(time.Hour))
	secondStream.sendRoute(t, secondReset.token, 2, "second-schedule-later-route", start.Add(2*time.Hour))

	if got, want := reportedToken(t, agent, nodeID), secondReset.token; got != want {
		t.Errorf("stats report schedule manipulation token %q, want %q", got, want)
	}

	clock.Advance(time.Hour)
	got := []string{await(ctx, t, "the first dispatch", driver.dispatched)}
	clock.Advance(time.Hour)
	for got[len(got)-1] != "second-schedule-later-route" {
		got = append(got, await(ctx, t, "the later dispatch", driver.dispatched))
	}

	stopAgent()
	for len(driver.dispatched) > 0 {
		got = append(got, <-driver.dispatched)
	}
	want := []string{"second-schedule-route", "second-schedule-later-route"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("dispatched entries mismatch (-want +got):\n%s", diff)
	}
}

// TestMainScheduleLoopStopsTimers checks that no entry's timer is left running
// once the loop that would act on it has returned.
func TestMainScheduleLoopStopsTimers(t *testing.T) {
	t.Parallel()

	clock := clockwork.NewFakeClock()
	nc := &nodeController{id: "node-a", clock: clock}
	es := nc.newEnactmentService(nil, &recordingDriver{}, "token")
	for _, id := range []string{"route-1", "route-2", "route-3"} {
		es.schedMgr.createEntry(clock.AfterFunc(time.Hour, func() {}), &schedpb.ReceiveRequestsMessageFromController{
			Request: &schedpb.ReceiveRequestsMessageFromController_CreateEntry{
				CreateEntry: &schedpb.CreateEntryRequest{Id: id},
			},
		})
	}

	ctx, cancel := context.WithCancel(baseContext(t))
	cancel()
	if err := es.mainScheduleLoop(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("mainScheduleLoop() = %v, want %v", err, context.Canceled)
	}
	for id, entry := range es.schedMgr.Entries {
		if entry.timer.Stop() {
			t.Errorf("timer of entry %q was still running", id)
		}
	}
}

// reportedToken returns the schedule manipulation token in the stats that a
// running agent exports for a node.
func reportedToken(t *testing.T, agent *Agent, nodeID string) string {
	t.Helper()

	agentStats, ok := statsMap.Get(fmt.Sprintf("%p", agent)).(*expvar.Map)
	if !ok {
		t.Fatal("agent exports no stats")
	}
	var stats struct {
		Enactment struct{ ScheduleManipulationToken string }
	}
	if err := json.Unmarshal([]byte(agentStats.Get(nodeID).String()), &stats); err != nil {
		t.Fatalf("decoding the stats of node %q: %v", nodeID, err)
	}
	return stats.Enactment.ScheduleManipulationToken
}

func await[T any](ctx context.Context, t *testing.T, what string, ch <-chan T) T {
	t.Helper()

	select {
	case v := <-ch:
		return v
	case <-ctx.Done():
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

// tokenCheckingFrontend is a scheduling frontend that refuses a Reset whose
// token is already in use. It hands each stream to the test once the agent has
// said Hello on it.
type tokenCheckingFrontend struct {
	schedpb.UnimplementedSchedulingServer

	resets  chan resetCall
	streams chan *frontendStream

	mu    sync.Mutex
	token string // guarded by mu
}

// resetCall is a Reset the frontend received and the error it answered with.
type resetCall struct {
	token string
	err   error
}

// frontendStream is the frontend's end of one ReceiveRequests stream. Sending
// on drop ends the stream with the given error.
type frontendStream struct {
	schedpb.Scheduling_ReceiveRequestsServer

	agentID string
	drop    chan error
}

// start serves the frontend until ctx is done and returns its address.
func (f *tokenCheckingFrontend) start(ctx context.Context, t *testing.T) string {
	t.Helper()

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "localhost:0")
	if err != nil {
		t.Fatalf("starting listener: %v", err)
	}
	srv := grpc.NewServer()
	schedpb.RegisterSchedulingServer(srv, f)
	served := make(chan error, 1)
	go func() { served <- srv.Serve(lis) }()
	context.AfterFunc(ctx, srv.Stop)
	t.Cleanup(func() {
		srv.Stop()
		if err := <-served; err != nil {
			t.Errorf("serving the frontend: %v", err)
		}
	})
	return lis.Addr().String()
}

func (f *tokenCheckingFrontend) Reset(_ context.Context, req *schedpb.ResetRequest) (*emptypb.Empty, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	token := req.GetScheduleManipulationToken()
	var err error
	if token == f.token {
		err = status.Error(codes.FailedPrecondition, "provided token matches existing token")
	}
	f.token = token
	f.resets <- resetCall{token: token, err: err}
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (f *tokenCheckingFrontend) ReceiveRequests(stream schedpb.Scheduling_ReceiveRequestsServer) error {
	msg, err := stream.Recv()
	if err != nil {
		return err
	}
	s := &frontendStream{
		Scheduling_ReceiveRequestsServer: stream,
		agentID:                          msg.GetHello().GetAgentId(),
		drop:                             make(chan error, 1),
	}
	f.streams <- s

	select {
	case err := <-s.drop:
		return err
	case <-stream.Context().Done():
		return context.Cause(stream.Context())
	}
}

// sendRoute schedules a route change and waits for the agent to accept it.
func (s *frontendStream) sendRoute(t *testing.T, token string, seqno uint64, id string, at time.Time) {
	t.Helper()

	err := s.Send(&schedpb.ReceiveRequestsMessageFromController{
		RequestId: int64(seqno),
		Request: &schedpb.ReceiveRequestsMessageFromController_CreateEntry{
			CreateEntry: &schedpb.CreateEntryRequest{
				ScheduleManipulationToken: token,
				Seqno:                     seqno,
				Id:                        id,
				Time:                      timestamppb.New(at),
				ConfigurationChange: &schedpb.CreateEntryRequest_SetRoute{
					SetRoute: &schedpb.SetRoute{To: "2001:db8:1::/48", Dev: "eth0", Via: "fe80::1"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("sending entry %q: %v", id, err)
	}
	msg, err := s.Recv()
	if err != nil {
		t.Fatalf("receiving the response to entry %q: %v", id, err)
	}
	resp := msg.GetResponse()
	if got, want := resp.GetRequestId(), int64(seqno); got != want {
		t.Fatalf("response to entry %q has request ID %d, want %d", id, got, want)
	}
	if err := status.FromProto(resp.GetStatus()).Err(); err != nil {
		t.Fatalf("agent refused entry %q: %v", id, err)
	}
}

// recordingDriver reports the ID of every entry it is asked to enact.
type recordingDriver struct {
	dispatched chan string
}

func (d *recordingDriver) Init(context.Context) error { return nil }
func (d *recordingDriver) Close() error               { return nil }
func (d *recordingDriver) Stats() any                 { return nil }

func (d *recordingDriver) Dispatch(_ context.Context, req *schedpb.CreateEntryRequest) error {
	d.dispatched <- req.GetId()
	return nil
}
