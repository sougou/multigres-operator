package multipooler

import (
	"slices"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	multigresv1alpha1 "github.com/numtide/multigres-operator/api/v1alpha1"
	"github.com/numtide/multigres-operator/pkg/resource-handler/controller/testutil"
)

func int32Ptr(i int32) *int32 {
	return &i
}

func TestMultiPoolerReconciler_Reconcile(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	_ = multigresv1alpha1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)

	tests := map[string]struct {
		mp              *multigresv1alpha1.MultiPooler
		existingObjects []client.Object
		failureConfig   *testutil.FailureConfig
		wantErr         bool
		wantRequeue     bool
		assertFunc      func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler)
	}{
		////----------------------------------------
		///   Success
		//------------------------------------------
		"create all resources for new MultiPooler": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			assertFunc: func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler) {
				// Verify StatefulSet was created
				sts := &appsv1.StatefulSet{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler", Namespace: "default"},
					sts); err != nil {
					t.Errorf("StatefulSet should exist: %v", err)
				}

				// Verify headless Service was created
				headlessSvc := &corev1.Service{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler-headless", Namespace: "default"},
					headlessSvc); err != nil {
					t.Errorf("Headless Service should exist: %v", err)
				}

				// Verify client Service was created
				clientSvc := &corev1.Service{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler", Namespace: "default"},
					clientSvc); err != nil {
					t.Errorf("Client Service should exist: %v", err)
				}

				// Verify defaults
				if *sts.Spec.Replicas != DefaultReplicas {
					t.Errorf(
						"StatefulSet replicas = %d, want %d",
						*sts.Spec.Replicas,
						DefaultReplicas,
					)
				}

				// Verify 3 containers
				if len(sts.Spec.Template.Spec.Containers) != 3 {
					t.Errorf(
						"StatefulSet containers = %d, want 3",
						len(sts.Spec.Template.Spec.Containers),
					)
				}

				// Verify finalizer
				updatedMP := &multigresv1alpha1.MultiPooler{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler", Namespace: "default"},
					updatedMP); err != nil {
					t.Fatalf("Failed to get MultiPooler: %v", err)
				}
				if !slices.Contains(updatedMP.Finalizers, finalizerName) {
					t.Errorf("Finalizer should be added")
				}
			},
		},
		"update existing resources": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "existing-multipooler",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{
					Replicas: int32Ptr(3),
				},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "existing-multipooler",
						Namespace: "default",
					},
					Spec: appsv1.StatefulSetSpec{
						Replicas: int32Ptr(1), // will be updated to 3
					},
					Status: appsv1.StatefulSetStatus{
						Replicas:      1,
						ReadyReplicas: 1,
					},
				},
				&corev1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "existing-multipooler-headless",
						Namespace: "default",
					},
				},
				&corev1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "existing-multipooler",
						Namespace: "default",
					},
				},
			},
			assertFunc: func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler) {
				sts := &appsv1.StatefulSet{}
				err := c.Get(t.Context(), types.NamespacedName{
					Name:      "existing-multipooler",
					Namespace: "default",
				}, sts)
				if err != nil {
					t.Fatalf("Failed to get StatefulSet: %v", err)
				}

				if *sts.Spec.Replicas != 3 {
					t.Errorf("StatefulSet replicas = %d, want 3", *sts.Spec.Replicas)
				}
			},
		},
		"MultiPooler with cellName": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "multipooler-zone1",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{
					CellName: "zone1",
				},
			},
			existingObjects: []client.Object{},
			assertFunc: func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler) {
				sts := &appsv1.StatefulSet{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "multipooler-zone1", Namespace: "default"},
					sts); err != nil {
					t.Fatalf("Failed to get StatefulSet: %v", err)
				}
				if sts.Labels["multigres.com/cell"] != "zone1" {
					t.Errorf(
						"StatefulSet cell label = %s, want zone1",
						sts.Labels["multigres.com/cell"],
					)
				}

				headlessSvc := &corev1.Service{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "multipooler-zone1-headless", Namespace: "default"},
					headlessSvc); err != nil {
					t.Fatalf("Failed to get headless Service: %v", err)
				}
				if headlessSvc.Labels["multigres.com/cell"] != "zone1" {
					t.Errorf(
						"Headless Service cell label = %s, want zone1",
						headlessSvc.Labels["multigres.com/cell"],
					)
				}

				clientSvc := &corev1.Service{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "multipooler-zone1", Namespace: "default"},
					clientSvc); err != nil {
					t.Fatalf("Failed to get client Service: %v", err)
				}
				if clientSvc.Labels["multigres.com/cell"] != "zone1" {
					t.Errorf(
						"Client Service cell label = %s, want zone1",
						clientSvc.Labels["multigres.com/cell"],
					)
				}
			},
		},
		"deletion with finalizer": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:              "test-multipooler-deletion",
					Namespace:         "default",
					DeletionTimestamp: &metav1.Time{Time: metav1.Now().Time},
					Finalizers:        []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&multigresv1alpha1.MultiPooler{
					ObjectMeta: metav1.ObjectMeta{
						Name:              "test-multipooler-deletion",
						Namespace:         "default",
						DeletionTimestamp: &metav1.Time{Time: metav1.Now().Time},
						Finalizers:        []string{finalizerName},
					},
					Spec: multigresv1alpha1.MultiPoolerSpec{},
				},
			},
			assertFunc: func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler) {
				updatedMP := &multigresv1alpha1.MultiPooler{}
				err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler-deletion", Namespace: "default"},
					updatedMP)
				if err == nil {
					t.Errorf(
						"MultiPooler object should be deleted but still exists (finalizers: %v)",
						updatedMP.Finalizers,
					)
				}
			},
		},
		"all replicas ready status": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler-ready",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{
					Replicas: int32Ptr(3),
				},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler-ready",
						Namespace: "default",
					},
					Spec: appsv1.StatefulSetSpec{
						Replicas: int32Ptr(3),
					},
					Status: appsv1.StatefulSetStatus{
						Replicas:      3,
						ReadyReplicas: 3,
					},
				},
			},
			assertFunc: func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler) {
				updatedMP := &multigresv1alpha1.MultiPooler{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler-ready", Namespace: "default"},
					updatedMP); err != nil {
					t.Fatalf("Failed to get MultiPooler: %v", err)
				}

				if !updatedMP.Status.Ready {
					t.Error("Status.Ready should be true")
				}
				if updatedMP.Status.Replicas != 3 {
					t.Errorf("Status.Replicas = %d, want 3", updatedMP.Status.Replicas)
				}
				if updatedMP.Status.ReadyReplicas != 3 {
					t.Errorf("Status.ReadyReplicas = %d, want 3", updatedMP.Status.ReadyReplicas)
				}
				if len(updatedMP.Status.Conditions) == 0 {
					t.Error("Status.Conditions should not be empty")
				} else {
					readyCondition := updatedMP.Status.Conditions[0]
					if readyCondition.Type != "Ready" {
						t.Errorf("Condition type = %s, want Ready", readyCondition.Type)
					}
					if readyCondition.Status != metav1.ConditionTrue {
						t.Errorf("Condition status = %s, want True", readyCondition.Status)
					}
				}

				if !slices.Contains(updatedMP.Finalizers, finalizerName) {
					t.Errorf("Finalizer should be present")
				}
			},
		},
		"verify 3 containers created": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler-containers",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{
					Postgres: multigresv1alpha1.MultiPoolerContainerSpec{
						Image: "postgres:15",
					},
				},
			},
			existingObjects: []client.Object{},
			assertFunc: func(t *testing.T, c client.Client, mp *multigresv1alpha1.MultiPooler) {
				sts := &appsv1.StatefulSet{}
				if err := c.Get(t.Context(),
					types.NamespacedName{Name: "test-multipooler-containers", Namespace: "default"},
					sts); err != nil {
					t.Fatalf("Failed to get StatefulSet: %v", err)
				}

				containers := sts.Spec.Template.Spec.Containers
				if len(containers) != 3 {
					t.Fatalf("Expected 3 containers, got %d", len(containers))
				}

				// Verify container names
				containerNames := make(map[string]bool)
				for _, c := range containers {
					containerNames[c.Name] = true
				}

				expectedContainers := []string{"multipooler", "pgctld", "postgres"}
				for _, name := range expectedContainers {
					if !containerNames[name] {
						t.Errorf("Container %s not found", name)
					}
				}

				// Verify custom postgres image
				for _, c := range containers {
					if c.Name == "postgres" && c.Image != "postgres:15" {
						t.Errorf("Postgres image = %s, want postgres:15", c.Image)
					}
				}
			},
		},
		////----------------------------------------
		///   Error
		//------------------------------------------
		"error on status update": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnStatusUpdate: testutil.FailOnObjectName("test-multipooler", testutil.ErrInjected),
			},
			wantErr: true,
		},
		"error on Get StatefulSet in updateStatus (network error)": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler-status",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler-status",
						Namespace: "default",
					},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnGet: testutil.FailKeyAfterNCalls(1, testutil.ErrNetworkTimeout),
			},
			wantErr: true,
		},
		"error on client Service create": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnCreate: func(obj client.Object) error {
					if svc, ok := obj.(*corev1.Service); ok && svc.Name == "test-multipooler" {
						return testutil.ErrPermissionError
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on client Service Update": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler",
						Namespace: "default",
					},
				},
				&corev1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler-headless",
						Namespace: "default",
					},
				},
				&corev1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler",
						Namespace: "default",
					},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnUpdate: func(obj client.Object) error {
					if svc, ok := obj.(*corev1.Service); ok && svc.Name == "test-multipooler" {
						return testutil.ErrInjected
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on Get client Service (network error)": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler-svc",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler-svc",
						Namespace: "default",
					},
				},
				&corev1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler-svc-headless",
						Namespace: "default",
					},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnGet: testutil.FailOnNamespacedKeyName(
					"test-multipooler-svc",
					"default",
					testutil.ErrNetworkTimeout,
				),
			},
			wantErr: true,
		},
		"error on headless Service create": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnCreate: func(obj client.Object) error {
					if svc, ok := obj.(*corev1.Service); ok && svc.Name == "test-multipooler-headless" {
						return testutil.ErrPermissionError
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on headless Service Update": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler",
						Namespace: "default",
					},
				},
				&corev1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler-headless",
						Namespace: "default",
					},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnUpdate: func(obj client.Object) error {
					if svc, ok := obj.(*corev1.Service); ok && svc.Name == "test-multipooler-headless" {
						return testutil.ErrInjected
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on Get headless Service (network error)": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler",
						Namespace: "default",
					},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnGet: func(key client.ObjectKey) error {
					if key.Name == "test-multipooler-headless" {
						return testutil.ErrNetworkTimeout
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on StatefulSet create": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnCreate: func(obj client.Object) error {
					if _, ok := obj.(*appsv1.StatefulSet); ok {
						return testutil.ErrPermissionError
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on StatefulSet Update": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{
					Replicas: int32Ptr(5),
				},
			},
			existingObjects: []client.Object{
				&appsv1.StatefulSet{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-multipooler",
						Namespace: "default",
					},
					Spec: appsv1.StatefulSetSpec{
						Replicas: int32Ptr(3),
					},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnUpdate: func(obj client.Object) error {
					if _, ok := obj.(*appsv1.StatefulSet); ok {
						return testutil.ErrInjected
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on Get StatefulSet (network error)": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-multipooler",
					Namespace:  "default",
					Finalizers: []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnGet: func(key client.ObjectKey) error {
					if key.Name == "test-multipooler" {
						return testutil.ErrNetworkTimeout
					}
					return nil
				},
			},
			wantErr: true,
		},
		"error on finalizer Update": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnUpdate: testutil.FailOnObjectName("test-multipooler", testutil.ErrInjected),
			},
			wantErr: true,
		},
		"deletion error on finalizer removal": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:              "test-multipooler-del",
					Namespace:         "default",
					DeletionTimestamp: &metav1.Time{Time: metav1.Now().Time},
					Finalizers:        []string{finalizerName},
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{
				&multigresv1alpha1.MultiPooler{
					ObjectMeta: metav1.ObjectMeta{
						Name:              "test-multipooler-del",
						Namespace:         "default",
						DeletionTimestamp: &metav1.Time{Time: metav1.Now().Time},
						Finalizers:        []string{finalizerName},
					},
					Spec: multigresv1alpha1.MultiPoolerSpec{},
				},
			},
			failureConfig: &testutil.FailureConfig{
				OnUpdate: testutil.FailOnObjectName("test-multipooler-del", testutil.ErrInjected),
			},
			wantErr: true,
		},
		"error on Get MultiPooler (network error)": {
			mp: &multigresv1alpha1.MultiPooler{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-multipooler",
					Namespace: "default",
				},
				Spec: multigresv1alpha1.MultiPoolerSpec{},
			},
			existingObjects: []client.Object{},
			failureConfig: &testutil.FailureConfig{
				OnGet: testutil.FailOnKeyName("test-multipooler", testutil.ErrNetworkTimeout),
			},
			wantErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Create base fake client
			baseClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithObjects(tc.existingObjects...).
				WithStatusSubresource(&multigresv1alpha1.MultiPooler{}).
				Build()

			fakeClient := client.Client(baseClient)
			// Wrap with failure injection if configured
			if tc.failureConfig != nil {
				fakeClient = testutil.NewFakeClientWithFailures(baseClient, tc.failureConfig)
			}

			reconciler := &MultiPoolerReconciler{
				Client: fakeClient,
				Scheme: scheme,
			}

			// Create the MultiPooler resource if not in existing objects
			mpInExisting := false
			for _, obj := range tc.existingObjects {
				if mp, ok := obj.(*multigresv1alpha1.MultiPooler); ok && mp.Name == tc.mp.Name {
					mpInExisting = true
					break
				}
			}
			if !mpInExisting {
				err := fakeClient.Create(t.Context(), tc.mp)
				if err != nil {
					t.Fatalf("Failed to create MultiPooler: %v", err)
				}
			}

			// Reconcile
			req := ctrl.Request{
				NamespacedName: types.NamespacedName{
					Name:      tc.mp.Name,
					Namespace: tc.mp.Namespace,
				},
			}

			result, err := reconciler.Reconcile(t.Context(), req)
			if (err != nil) != tc.wantErr {
				t.Errorf("Reconcile() error = %v, wantErr %v", err, tc.wantErr)
				return
			}
			if tc.wantErr {
				return
			}

			// NOTE: Check for requeue delay when we need to support such setup.
			_ = result

			// Run custom assertions if provided
			if tc.assertFunc != nil {
				tc.assertFunc(t, fakeClient, tc.mp)
			}
		})
	}
}

func TestMultiPoolerReconciler_ReconcileNotFound(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = multigresv1alpha1.AddToScheme(scheme)
	_ = appsv1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)

	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		Build()

	reconciler := &MultiPoolerReconciler{
		Client: fakeClient,
		Scheme: scheme,
	}

	// Reconcile non-existent resource
	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Name:      "nonexistent-multipooler",
			Namespace: "default",
		},
	}

	result, err := reconciler.Reconcile(t.Context(), req)
	if err != nil {
		t.Errorf("Reconcile() should not error on NotFound, got: %v", err)
	}
	if result.RequeueAfter > 0 {
		t.Errorf("Reconcile() should not requeue on NotFound")
	}
}
