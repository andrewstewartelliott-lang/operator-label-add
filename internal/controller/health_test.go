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
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeCache reports a fixed sync state.
type fakeCache struct{ synced bool }

func (f fakeCache) WaitForCacheSync(context.Context) bool { return f.synced }

var _ = Describe("CacheSyncedCheck", func() {
	req := httptest.NewRequest("GET", "/readyz", nil)

	It("fails while the cache has not synced", func() {
		Expect(CacheSyncedCheck(fakeCache{synced: false})(req)).To(MatchError(ContainSubstring("not synced")))
	})

	It("passes once the cache has synced", func() {
		Expect(CacheSyncedCheck(fakeCache{synced: true})(req)).To(Succeed())
	})
})
