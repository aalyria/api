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
	"time"

	"github.com/cenkalti/backoff/v7"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// Each RPC waits about 30s in total across its retries.
	retryAttempts = 6
	retryBackoff  = time.Second

	// Max delay for exponential backoff in between retries
	maxRetryBackoff = 15 * time.Second

	// Each wait changes randomly by up to 50%, so concurrent callers do not
	// retry at the same time.
	retryJitter = 0.5

	// defaultRPCTimeout bounds a single attempt of a typical unary NBI RPC.
	defaultRPCTimeout = 30 * time.Second
)

// isTransientError reports whether a retry after err can succeed.
func isTransientError(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.ResourceExhausted, codes.Aborted, codes.DeadlineExceeded:
		return true
	default:
		return false
	}
}

// withRetry calls fn until it succeeds, fails with a permanent error, or
// reaches retryAttempts. fn must be safe to repeat. timeout limits each
// attempt. It returns the last error from fn, or the cause if ctx stops.
func withRetry(ctx context.Context, timeout time.Duration, fn func(ctx context.Context) error) error {
	bo := &backoff.ExponentialBackOff{
		InitialInterval:     retryBackoff,
		RandomizationFactor: retryJitter,
		Multiplier:          2,
		MaxInterval:         maxRetryBackoff,
	}
	_, err := backoff.Retry(ctx, func() (struct{}, error) {
		attemptCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		err := fn(attemptCtx)
		if err != nil && !isTransientError(err) {
			return struct{}{}, backoff.Permanent(err)
		}
		return struct{}{}, err
	},
		backoff.WithBackOff(bo),
		backoff.WithMaxTries(retryAttempts),
		// Remove the default 15 minute limit. It can stop RPCs that have long
		// timeouts.
		backoff.WithMaxElapsedTime(0),
	)
	return unwrapRetryError(err)
}

// unwrapRetryError returns the last error from fn, or the cause that stopped
// the retries.
func unwrapRetryError(err error) error {
	re := backoff.AsRetryError(err)
	if re == nil {
		return err
	}
	if errors.Is(re.Cause, backoff.ErrPermanent) || errors.Is(re.Cause, backoff.ErrExhausted) {
		return re.LastErr
	}
	return re.Cause
}
