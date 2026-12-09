/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"net/http"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/healthz"
)

// cacheSyncTimeout bounds how long one readiness probe waits on the cache,
// so a probe answers well inside the kubelet's default 1s probe timeout.
const cacheSyncTimeout = 500 * time.Millisecond

// CacheSyncWaiter is the part of cache.Cache that CacheSyncedCheck needs.
type CacheSyncWaiter interface {
	WaitForCacheSync(ctx context.Context) bool
}

// CacheSyncedCheck returns a readiness check that fails until the manager's
// informer cache has started and finished its initial sync. Until then the
// controller cannot see Pods, so the replica should not report ready.
func CacheSyncedCheck(c CacheSyncWaiter) healthz.Checker {
	return func(req *http.Request) error {
		ctx, cancel := context.WithTimeout(req.Context(), cacheSyncTimeout)
		defer cancel()
		if !c.WaitForCacheSync(ctx) {
			return errors.New("informer cache has not synced yet")
		}
		return nil
	}
}
