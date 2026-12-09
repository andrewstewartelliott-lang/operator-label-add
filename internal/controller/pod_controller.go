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

package controller // package holding the operator's reconcilers

import (
	"context" // context.Context carries deadlines, cancellation and the logger

	corev1 "k8s.io/api/core/v1"                    // core Kubernetes types, including Pod
	apierrors "k8s.io/apimachinery/pkg/api/errors" // helpers to classify API errors (e.g. NotFound)
	"k8s.io/apimachinery/pkg/runtime"              // runtime.Scheme maps Go types to Kubernetes kinds
	ctrl "sigs.k8s.io/controller-runtime"          // top-level controller-runtime API (Request, Result, Manager)
	"sigs.k8s.io/controller-runtime/pkg/builder"   // builder options such as WithPredicates
	"sigs.k8s.io/controller-runtime/pkg/client"    // Kubernetes client used to Get and Patch objects
	"sigs.k8s.io/controller-runtime/pkg/event"     // event types passed to predicates
	logf "sigs.k8s.io/controller-runtime/pkg/log"  // structured logger tied to the context
	"sigs.k8s.io/controller-runtime/pkg/predicate" // filters that decide which events trigger Reconcile
)

const (
	// LabelKey is the label the operator ensures is present on every new Pod.
	LabelKey = "app.aelliott.io/label" // label key to add
	// LabelValue is the value written when the label is absent.
	LabelValue = "true" // label value to set
)

// PodReconciler adds LabelKey=LabelValue to newly-created Pods that lack it.
type PodReconciler struct {
	client.Client                 // embedded client: gives r.Get, r.Patch, etc.
	Scheme        *runtime.Scheme // type registry, used by the manager for (de)serialization
}

// Least privilege: the operator only needs to read pods and patch their metadata.
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch;patch

// Reconcile is called for every Pod creation event (see SetupWithManager).
// If the Pod does not carry the label key, the label is added via a merge
// patch and a log line is written.
func (r *PodReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx) // get a logger pre-populated with the Pod's name/namespace

	var pod corev1.Pod                                           // holder for the Pod we are reconciling
	if err := r.Get(ctx, req.NamespacedName, &pod); err != nil { // fetch the Pod from the cache by namespace/name
		// The Pod may have been deleted between the event and this reconcile.
		if apierrors.IsNotFound(err) { // Pod no longer exists
			recordOutcome(OutcomeNotFound) // count it for Prometheus
			return ctrl.Result{}, nil      // done, no retry
		}
		recordOutcome(OutcomeError) // any other read failure
		return ctrl.Result{}, err   // requeue with backoff
	}

	// Pods that are already being deleted are left alone.
	if !pod.DeletionTimestamp.IsZero() { // a set DeletionTimestamp means the Pod is terminating
		recordOutcome(OutcomeTerminating) // count skipped terminating Pods
		return ctrl.Result{}, nil         // nothing to do, don't requeue
	}

	// "If it does not exist": only the presence of the key matters. A pod
	// that already has the key (with any value) is not modified.
	if _, ok := pod.Labels[LabelKey]; ok { // check for the key (reading a nil map is safe in Go)
		recordOutcome(OutcomeAlreadyLabeled) // count Pods that needed no change
		return ctrl.Result{}, nil            // label already there, nothing to do
	}

	original := pod.DeepCopy() // snapshot of the Pod before changes, used as the patch base
	if pod.Labels == nil {     // a Pod with no labels has a nil map
		pod.Labels = map[string]string{} // initialise it so we can write to it without panicking
	}
	pod.Labels[LabelKey] = LabelValue // add the label to our in-memory copy

	if err := r.Patch(ctx, &pod, client.MergeFrom(original)); err != nil { // send only the diff (the new label) as a JSON merge patch
		if apierrors.IsNotFound(err) { // Pod was deleted before the patch landed
			recordOutcome(OutcomeNotFound) // count it for Prometheus
			return ctrl.Result{}, nil      // nothing left to label, don't retry
		}
		log.Error(err, "failed to add label to pod", "label", LabelKey) // log any other failure
		recordOutcome(OutcomeError)                                     // count failed patches
		return ctrl.Result{}, err                                       // returning the error makes controller-runtime requeue with backoff
	}

	// The logger from the context already carries the Pod's name and namespace.
	log.Info("added label to pod", "label", LabelKey+"="+LabelValue) // record the successful change
	recordOutcome(OutcomeLabeled)                                    // count successfully labelled Pods
	return ctrl.Result{}, nil                                        // success, no requeue
}

// createOnly passes Create events through and drops Update, Delete and
// Generic events, so the operator reacts only to newly-created Pods.
var createOnly = predicate.Funcs{
	CreateFunc:  func(event.CreateEvent) bool { return true },   // reconcile on Pod creation
	UpdateFunc:  func(event.UpdateEvent) bool { return false },  // ignore Pod updates
	DeleteFunc:  func(event.DeleteEvent) bool { return false },  // ignore Pod deletions
	GenericFunc: func(event.GenericEvent) bool { return false }, // ignore generic/external events
}

// SetupWithManager sets up the controller with the Manager.
func (r *PodReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr). // start building a controller owned by the manager
							For(&corev1.Pod{}, builder.WithPredicates(createOnly)). // watch Pods, filtered to create events only
							Named("pod").                                           // controller name, used in logs and metrics
							Complete(r)                                             // register r as the reconciler and start watching
}
