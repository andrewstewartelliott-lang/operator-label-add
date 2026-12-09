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
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

// Outcome values for the "outcome" label of podsReconciledTotal.
const (
	OutcomeLabeled        = "labeled"         // label was added to the Pod
	OutcomeAlreadyLabeled = "already_labeled" // Pod already had the label key
	OutcomeTerminating    = "terminating"     // Pod was being deleted, skipped
	OutcomeNotFound       = "not_found"       // Pod was gone before it could be read or patched
	OutcomeError          = "error"           // reading or patching the Pod failed; will be retried
)

// podsReconciledTotal counts Pod reconciles, broken down by what happened.
// It is served on the manager's existing /metrics endpoint alongside the
// built-in controller_runtime_* metrics.
var podsReconciledTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "pod_labeler_pods_reconciled_total",
		Help: "Number of Pod reconciles performed by the pod-labeler operator, by outcome.",
	},
	[]string{"outcome"},
)

func init() {
	// Register with controller-runtime's global registry so the manager's
	// metrics server exposes it.
	metrics.Registry.MustRegister(podsReconciledTotal)

	// Pre-create every series so each outcome shows 0 instead of being
	// missing until it first happens (makes rate() and alerts reliable).
	for _, o := range []string{OutcomeLabeled, OutcomeAlreadyLabeled, OutcomeTerminating, OutcomeNotFound, OutcomeError} {
		podsReconciledTotal.WithLabelValues(o)
	}
}

// recordOutcome increments the reconcile counter for the given outcome.
func recordOutcome(outcome string) {
	podsReconciledTotal.WithLabelValues(outcome).Inc()
}
