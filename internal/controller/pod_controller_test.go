package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

var _ = Describe("Pod Controller", func() {

	var (
		reconciler *PodReconciler
		ctx        context.Context
	)

	BeforeEach(func() {
		ctx = context.Background()

		cl := fake.NewClientBuilder().WithScheme(clientgoscheme.Scheme).Build()

		// Create PodReconciler with fake client and fake event recorder
		reconciler = &PodReconciler{
			Client:   cl,
			Recorder: record.NewFakeRecorder(10),
			Scheme:   clientgoscheme.Scheme,
		}
	})

	Context("When reconciling a Pod with the annotation set", func() {
		It("should add the pod-name label and emit event", func() {
			pod := &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-pod",
					Namespace: "default",
					Annotations: map[string]string{
						"example.com/add-pod-name-label": "true",
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{Name: "nginx", Image: "nginx"},
					},
				},
			}

			// Create the Pod in the fake client
			err := reconciler.Client.Create(ctx, pod)
			Expect(err).ToNot(HaveOccurred())

			// Call Reconcile with the Pod's NamespacedName
			req := reconcile.Request{
				NamespacedName: types.NamespacedName{Name: "test-pod", Namespace: "default"},
			}
			res, err := reconciler.Reconcile(ctx, req)
			Expect(err).ToNot(HaveOccurred())
			Expect(res).To(Equal(reconcile.Result{}))

			// Fetch the updated Pod
			updatedPod := &corev1.Pod{}
			err = reconciler.Client.Get(ctx, types.NamespacedName{Name: "test-pod", Namespace: "default"}, updatedPod)
			Expect(err).ToNot(HaveOccurred())

			// Assert the label was added
			val, exists := updatedPod.Labels["example.com/pod-name"]
			Expect(exists).To(BeTrue())
			Expect(val).To(Equal("test-pod"))

			// Assert event was emitted
			// The fake recorder puts events in a channel; check that the event was recorded
			select {
			case event := <-reconciler.Recorder.(*record.FakeRecorder).Events:
				Expect(event).To(ContainSubstring("CustomLabelAdded"))
				Expect(event).To(ContainSubstring("test-pod"))
			default:
				Fail("expected an event to be recorded")
			}
		})
	})
})
