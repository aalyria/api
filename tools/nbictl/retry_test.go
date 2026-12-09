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

package nbictl

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fakeRPC returns errs in sequence and then nil. It records the time of each
// call.
type fakeRPC struct {
	errs  []error
	calls []time.Time
}

func (f *fakeRPC) call(context.Context) error {
	f.calls = append(f.calls, time.Now())
	if len(f.calls) <= len(f.errs) {
		return f.errs[len(f.calls)-1]
	}
	return nil
}

func TestWithRetry_RetriesTransientErrors(t *testing.T) {
	t.Parallel()

	for _, code := range []codes.Code{codes.Unavailable, codes.ResourceExhausted, codes.Aborted, codes.DeadlineExceeded} {
		t.Run(code.String(), func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				rpc := &fakeRPC{errs: []error{status.Error(code, "transient")}}

				if err := withRetry(t.Context(), time.Second, rpc.call); err != nil {
					t.Fatalf("withRetry = %v, want nil", err)
				}
				if got := len(rpc.calls); got != 2 {
					t.Errorf("calls = %d, want 2", got)
				}
			})
		})
	}
}

func TestWithRetry_StopsOnPermanentError(t *testing.T) {
	t.Parallel()

	for _, err := range []error{
		status.Error(codes.InvalidArgument, "bad"),
		status.Error(codes.NotFound, "gone"),
		status.Error(codes.Internal, "bug"),
		errors.New("not a status"),
	} {
		t.Run(err.Error(), func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				rpc := &fakeRPC{errs: []error{err}}

				if got := withRetry(t.Context(), time.Second, rpc.call); !errors.Is(got, err) {
					t.Errorf("withRetry = %v, want %v", got, err)
				}
				if got := len(rpc.calls); got != 1 {
					t.Errorf("calls = %d, want 1", got)
				}
			})
		})
	}
}

func TestWithRetry_GivesUpAfterRetryAttempts(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		rpc := &fakeRPC{}
		for range retryAttempts + 1 {
			rpc.errs = append(rpc.errs, status.Error(codes.Unavailable, "down"))
		}

		if got := withRetry(t.Context(), time.Second, rpc.call); status.Code(got) != codes.Unavailable {
			t.Errorf("withRetry = %v, want code Unavailable", got)
		}
		if got := len(rpc.calls); got != retryAttempts {
			t.Errorf("calls = %d, want %d", got, retryAttempts)
		}
	})
}

func TestWithRetry_RetriesAttemptThatTimesOut(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		fn := func(ctx context.Context) error {
			calls++
			if calls == 1 {
				<-ctx.Done()
				return status.FromContextError(ctx.Err()).Err()
			}
			return nil
		}

		if err := withRetry(t.Context(), time.Second, fn); err != nil {
			t.Fatalf("withRetry = %v, want nil", err)
		}
		if calls != 2 {
			t.Errorf("calls = %d, want 2", calls)
		}
	})
}

func TestWithRetry_StopsWaitingWhenContextIsCanceled(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		calls := 0
		fn := func(context.Context) error {
			calls++
			cancel()
			return status.Error(codes.Unavailable, "down")
		}

		if got := withRetry(ctx, time.Second, fn); !errors.Is(got, context.Canceled) {
			t.Errorf("withRetry = %v, want context.Canceled", got)
		}
		if calls != 1 {
			t.Errorf("calls = %d, want 1", calls)
		}
	})
}

func TestWithRetry_WaitsWithJitteredExponentialBackoff(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		rpc := &fakeRPC{}
		for range retryAttempts - 1 {
			rpc.errs = append(rpc.errs, status.Error(codes.Unavailable, "down"))
		}

		if err := withRetry(t.Context(), time.Second, rpc.call); err != nil {
			t.Fatalf("withRetry = %v, want nil", err)
		}
		for i := range retryAttempts - 1 {
			nominal := min(retryBackoff<<i, maxRetryBackoff)
			low := time.Duration(float64(nominal) * (1 - retryJitter))
			high := time.Duration(float64(nominal)*(1+retryJitter)) + 1
			if got := rpc.calls[i+1].Sub(rpc.calls[i]); got < low || got > high {
				t.Errorf("wait before retry %d = %s, want within [%s, %s]", i+1, got, low, high)
			}
		}
	})
}
