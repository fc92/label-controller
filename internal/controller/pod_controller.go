/*
Copyright 2025.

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

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// PodReconciler reconciles a Pod object
type PodReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core,resources=pods/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Pod object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
func (r *PodReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx).WithValues("pod", req.NamespacedName)

	// Fetch the Pod object
	var pod corev1.Pod
	if err := r.Get(ctx, req.NamespacedName, &pod); err != nil {
		log.Error(err, "unable to fetch Pod")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Check if annotation "example.com/add-pod-name-label" exists with value "true"
	if pod.Annotations == nil {
		log.Info("no annotations, skipping")
		return ctrl.Result{}, nil
	}
	val, found := pod.Annotations["example.com/add-pod-name-label"]
	if !found || val != "true" {
		log.Info("required annotation not found or false, skipping")
		return ctrl.Result{}, nil
	}

	// Check if label already exists
	if pod.Labels != nil {
		if _, exists := pod.Labels["example.com/pod-name"]; exists {
			log.Info("label already exists, nothing to do")
			return ctrl.Result{}, nil
		}
	} else {
		pod.Labels = make(map[string]string)
	}

	// Add the label with the pod's name
	pod.Labels["example.com/pod-name"] = pod.Name

	// Update the Pod with the new label
	if err := r.Update(ctx, &pod); err != nil {
		log.Error(err, "failed to update Pod with new label")
		return ctrl.Result{}, err
	}

	log.Info("successfully added label to pod")

	r.Recorder.Eventf(&pod,
		corev1.EventTypeNormal,
		"CustomLabelAdded",
		"Pod %s a reçu le label pod-name", pod.Name)

	return ctrl.Result{}, nil
}

func (r *PodReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Recorder = mgr.GetEventRecorderFor("pod-controller")
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Pod{}).
		Complete(r)
}
