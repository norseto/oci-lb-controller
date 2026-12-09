package controller

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/oracle/oci-go-sdk/v65/common"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"

	api "github.com/norseto/oci-lb-controller/api/v1alpha1"
	"github.com/norseto/oci-lb-controller/internal/controller/models"
)

var _ = Describe("EndpointsHandler multi-service", func() {
	It("updates only LBRegistrar matching modified Endpoints", func() {
		ctx := context.Background()
		scheme := runtime.NewScheme()
		Expect(corev1.AddToScheme(scheme)).To(Succeed())
		Expect(api.AddToScheme(scheme)).To(Succeed())

		recorder := record.NewFakeRecorder(10)

		testEndpoints := &corev1.Endpoints{ //nolint:staticcheck
			ObjectMeta: metav1.ObjectMeta{
				Name:      "svc-target",
				Namespace: "test-ns",
			},
		}

		registrarTarget := &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{
				Name: "registrar-target",
			},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "lb1",
				BackendSetName: "backend1",
				Services: []api.ServiceSpec{{
					Name:              "svc-target",
					Namespace:         "test-ns",
					Port:              intstr.FromInt(80),
					FilterByEndpoints: true,
				}},
			},
			Status: api.LBRegistrarStatus{
				Phase: api.PhaseReady,
			},
		}

		registrarOther := &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{
				Name: "registrar-other",
			},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "lb2",
				BackendSetName: "backend2",
				Services: []api.ServiceSpec{{
					Name:              "svc-other",
					Namespace:         "test-ns",
					Port:              intstr.FromInt(80),
					FilterByEndpoints: true,
				}},
			},
			Status: api.LBRegistrarStatus{
				Phase: api.PhaseReady,
			},
		}

		registrarNoFilter := &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{
				Name: "registrar-nofilter",
			},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "lb3",
				BackendSetName: "backend3",
				Services: []api.ServiceSpec{{
					Name:              "svc-target",
					Namespace:         "test-ns",
					Port:              intstr.FromInt(80),
					FilterByEndpoints: false,
				}},
			},
			Status: api.LBRegistrarStatus{
				Phase: api.PhaseReady,
			},
		}

		client := fake.NewClientBuilder().
			WithScheme(scheme).
			WithRuntimeObjects(registrarTarget, registrarOther, registrarNoFilter).
			WithStatusSubresource(&api.LBRegistrar{}).
			Build()

		handler := &EndpointsHandler{
			Client:   client,
			Recorder: recorder,
		}

		handler.handleEndpointsChange(ctx, testEndpoints)

		updatedTarget := &api.LBRegistrar{}
		keyTarget := types.NamespacedName{Name: registrarTarget.Name, Namespace: registrarTarget.Namespace}
		Expect(client.Get(ctx, keyTarget, updatedTarget)).To(Succeed())
		Expect(updatedTarget.Status.Phase).To(Equal(api.PhasePending))

		updatedOther := &api.LBRegistrar{}
		keyOther := types.NamespacedName{Name: registrarOther.Name, Namespace: registrarOther.Namespace}
		Expect(client.Get(ctx, keyOther, updatedOther)).To(Succeed())
		Expect(updatedOther.Status.Phase).To(Equal(api.PhaseReady))

		updatedNoFilter := &api.LBRegistrar{}
		keyNoFilter := types.NamespacedName{Name: registrarNoFilter.Name, Namespace: registrarNoFilter.Namespace}
		Expect(client.Get(ctx, keyNoFilter, updatedNoFilter)).To(Succeed())
		Expect(updatedNoFilter.Status.Phase).To(Equal(api.PhaseReady))
	})
})

func TestEndpointsHandlerRegistersAffectedBackendSet(t *testing.T) {
	type registration struct {
		backend string
		port    int
		nodes   string
		weight  int
	}
	for _, tc := range []struct {
		name          string
		sharedBackend string
		portOnly      bool
		legacyReady   bool
		updatePhase   string
		mutateSpec    func(*api.LBRegistrar)
		want          []registration
	}{
		{
			name: "distinct backend sets", sharedBackend: "independent",
			want: []registration{{"affected", 30080, "node-a", 2}},
		},
		{
			name: "shared backend set", sharedBackend: "affected",
			want: []registration{{"affected", 30080, "node-a", 2}, {"affected", 30082, "node-a,node-b", 1}},
		},
		{
			name: "changed named port with the same ready IP", sharedBackend: "independent", portOnly: true,
			want: []registration{{"affected", 30443, "node-a", 2}},
		},
		{
			name: "weight changes while pending", sharedBackend: "independent", updatePhase: api.PhasePending,
			mutateSpec: func(registrar *api.LBRegistrar) { registrar.Spec.Services[1].Weight = 9 },
			want: []registration{
				{"affected", 30080, "node-a", 2}, {"unrelated", 30081, "node-a,node-b", 9}, {"independent", 30082, "node-a,node-b", 1},
			},
		},
		{
			name: "filter disabled while pending", sharedBackend: "independent", updatePhase: api.PhasePending,
			mutateSpec: func(registrar *api.LBRegistrar) { registrar.Spec.Services[0].FilterByEndpoints = false },
			want: []registration{
				{"affected", 30080, "node-a,node-b", 2}, {"unrelated", 30081, "node-a,node-b", 3}, {"independent", 30082, "node-a,node-b", 1},
			},
		},
		{
			name: "weight changes while ready before the Endpoints event", sharedBackend: "independent", updatePhase: api.PhaseReady,
			mutateSpec: func(registrar *api.LBRegistrar) { registrar.Spec.Services[1].Weight = 9 },
			want: []registration{
				{"affected", 30080, "node-a", 2}, {"unrelated", 30081, "node-a,node-b", 9}, {"independent", 30082, "node-a,node-b", 1},
			},
		},
		{
			name: "legacy ready without an observed generation", sharedBackend: "independent", legacyReady: true,
			want: []registration{
				{"affected", 30080, "node-a", 2}, {"unrelated", 30081, "node-a,node-b", 3}, {"independent", 30082, "node-a,node-b", 1},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			ctx := context.Background()
			initialGeneration := int64(4)
			registrar := &api.LBRegistrar{
				ObjectMeta: metav1.ObjectMeta{Name: "registrar", Generation: initialGeneration},
				Spec: api.LBRegistrarSpec{
					LoadBalancerId: "lb",
					BackendSetName: tc.sharedBackend,
					Weight:         1,
					Services: []api.ServiceSpec{
						{Name: "changed", Namespace: "default", Port: intstr.FromString("http"), FilterByEndpoints: true, BackendSetName: "affected", Weight: 2},
						{Name: "other", Namespace: "default", Port: intstr.FromInt(80), BackendSetName: "unrelated", Weight: 3},
						{Name: "last", Namespace: "default", Port: intstr.FromInt(80)},
					},
				},
				Status: api.LBRegistrarStatus{Phase: api.PhaseReady},
			}
			if !tc.legacyReady {
				registrar.Status.ObservedGeneration = &initialGeneration
			}
			// Keep Endpoints for backward compatibility coverage.
			before := &corev1.Endpoints{ //nolint:staticcheck
				ObjectMeta: metav1.ObjectMeta{Name: "changed", Namespace: "default"},
			}
			after := before.DeepCopy()
			after.Subsets = []corev1.EndpointSubset{{ //nolint:staticcheck
				Addresses: []corev1.EndpointAddress{{IP: "10.0.0.1"}},
				Ports:     []corev1.EndpointPort{{Name: "http", Port: 80, Protocol: corev1.ProtocolTCP}},
			}}
			if tc.portOnly {
				before = after.DeepCopy()
				after.Subsets[0].Ports[0].Port = 443
			}
			objects := []client.Object{registrar, after,
				&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-a"}},
				&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-b"}},
				&corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{Name: "pod", Namespace: "default"},
					Spec:       corev1.PodSpec{NodeName: "node-a"},
					Status:     corev1.PodStatus{PodIP: "10.0.0.1"},
				},
			}
			for i, svc := range registrar.Spec.Services {
				objects = append(objects, &corev1.Service{
					ObjectMeta: metav1.ObjectMeta{Name: svc.Name, Namespace: svc.Namespace},
					Spec: corev1.ServiceSpec{
						Type:  corev1.ServiceTypeNodePort,
						Ports: []corev1.ServicePort{{Name: "http", Port: 80, TargetPort: intstr.FromInt(80), NodePort: 30080 + int32(i)}},
					},
				})
			}
			clnt := fake.NewClientBuilder().WithScheme(setupScheme(t)).WithObjects(objects...).
				WithStatusSubresource(registrar).Build()
			if tc.portOnly {
				service := &corev1.Service{}
				g.Expect(clnt.Get(ctx, client.ObjectKeyFromObject(after), service)).To(Succeed())
				service.Spec.Ports[0].TargetPort = intstr.FromInt(443)
				service.Spec.Ports[0].NodePort = 30443
				g.Expect(clnt.Update(ctx, service)).To(Succeed())
			}
			recorder := record.NewFakeRecorder(4)
			handler := &EndpointsHandler{Client: clnt, Recorder: recorder}
			originalProvider, originalGet, originalRegister := getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc
			t.Cleanup(func() {
				getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc = originalProvider, originalGet, originalRegister
			})
			getConfigurationProviderFunc = func(context.Context, client.Client, *api.LBRegistrar) (common.ConfigurationProvider, error) {
				return nil, nil
			}
			var preflight []string
			getBackendSetFunc = func(
				_ context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec,
			) ([]*models.LoadBalanceTarget, error) {
				preflight = append(preflight, spec.BackendSetName)
				return nil, nil
			}
			var calls []registration
			registerBackendsFunc = func(
				_ context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec, nodes *corev1.NodeList,
			) error {
				names := make([]string, 0, len(nodes.Items))
				for _, node := range nodes.Items {
					names = append(names, node.Name)
				}
				slices.Sort(names)
				calls = append(calls, registration{spec.BackendSetName, spec.NodePort, strings.Join(names, ","), spec.Weight})
				return nil
			}
			r := &LBRegistrarReconciler{Client: clnt, Recorder: recorder}
			req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(registrar)}
			updateSpec := func() {
				t.Helper()
				g.Expect(clnt.Get(ctx, req.NamespacedName, registrar)).To(Succeed())
				tc.mutateSpec(registrar)
				registrar.Generation++
				g.Expect(clnt.Update(ctx, registrar)).To(Succeed())
			}
			if tc.updatePhase == api.PhaseReady {
				updateSpec()
				_, err := r.Reconcile(ctx, req)
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(clnt.Get(ctx, req.NamespacedName, registrar)).To(Succeed())
				g.Expect(calls).To(BeEmpty(), "standalone Ready spec updates must not register backends")
				g.Expect(preflight).To(BeEmpty(), "standalone Ready spec updates must not start preflight")
				g.Expect(registrar.Status.Phase).To(Equal(api.PhaseReady))
				g.Expect(registrar.Status.ObservedGeneration).To(Equal(&initialGeneration))
			}
			handler.Update(ctx, event.TypedUpdateEvent[client.Object]{ObjectOld: before, ObjectNew: after}, nil)
			current := &api.LBRegistrar{}
			g.Expect(clnt.Get(ctx, req.NamespacedName, current)).To(Succeed())
			wantSelection := []string{"default/changed"}
			observedGeneration := &initialGeneration
			if tc.legacyReady || tc.updatePhase == api.PhaseReady {
				wantSelection = nil
			}
			if tc.legacyReady {
				observedGeneration = nil
			}
			g.Expect(current.Status.Phase).To(Equal(api.PhasePending))
			g.Expect(current.Status.PendingServices).To(Equal(wantSelection))
			g.Expect(current.Status.ObservedGeneration).To(Equal(observedGeneration))
			if tc.updatePhase == api.PhasePending {
				updateSpec()
			}

			reconcile := func() {
				t.Helper()
				for range 3 {
					result, err := r.Reconcile(ctx, req)
					g.Expect(err).NotTo(HaveOccurred())
					g.Expect(result).To(Equal(ctrl.Result{}))
				}
				completed := &api.LBRegistrar{}
				g.Expect(clnt.Get(ctx, req.NamespacedName, completed)).To(Succeed())
				g.Expect(completed.Status.Phase).To(Equal(api.PhaseReady))
				g.Expect(completed.Status.PendingServices).To(BeEmpty())
				g.Expect(completed.Status.ObservedGeneration).To(Equal(&completed.Generation))
			}
			reconcile()
			var wantPreflight []string
			if tc.sharedBackend == "affected" {
				wantPreflight = []string{"affected"}
			}
			if tc.mutateSpec != nil || tc.legacyReady {
				wantPreflight = []string{tc.sharedBackend}
			}
			g.Expect(preflight).To(Equal(wantPreflight))
			g.Expect(calls).To(Equal(tc.want))
			if tc.portOnly || tc.mutateSpec != nil || tc.legacyReady {
				return
			}

			calls, preflight = nil, nil
			nodeHandler := &NodeHandler{Client: clnt, Recorder: recorder}
			node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-a"}}
			nodeHandler.Create(ctx, event.TypedCreateEvent[client.Object]{Object: node}, nil)
			reconcile()
			wantFull := []registration{
				{"affected", 30080, "node-a", 2}, {"unrelated", 30081, "node-a,node-b", 3}, {tc.sharedBackend, 30082, "node-a,node-b", 1},
			}
			g.Expect(calls).To(Equal(wantFull))
			g.Expect(preflight).To(Equal([]string{tc.sharedBackend}))
		})
	}
}

func TestEndpointsHandlerMergesPendingWork(t *testing.T) {
	ctx := context.Background()
	generation := int64(4)
	registrar := &api.LBRegistrar{
		ObjectMeta: metav1.ObjectMeta{Name: "registrar", Generation: generation},
		Spec: api.LBRegistrarSpec{
			Service: &api.ServiceSpec{Name: "legacy", Namespace: "default", FilterByEndpoints: true},
			Services: []api.ServiceSpec{
				{Name: "first", Namespace: "default", FilterByEndpoints: true},
				{Name: "second", Namespace: "default", FilterByEndpoints: true},
				{Name: "concurrent", Namespace: "default", FilterByEndpoints: true},
			},
		},
		Status: api.LBRegistrarStatus{Phase: api.PhaseReady, ObservedGeneration: &generation},
	}
	key := client.ObjectKeyFromObject(registrar)
	var failWrite, addConcurrent, changeSpec bool
	clnt := fake.NewClientBuilder().WithScheme(setupScheme(t)).WithObjects(registrar).
		WithStatusSubresource(registrar).
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourceUpdate: func(
				ctx context.Context, clnt client.Client, resource string, obj client.Object,
				opts ...client.SubResourceUpdateOption,
			) error {
				if failWrite {
					return errors.New("status persistence unavailable")
				}
				if addConcurrent || changeSpec {
					current := &api.LBRegistrar{}
					if err := clnt.Get(ctx, key, current); err != nil {
						return err
					}
					if addConcurrent {
						addConcurrent = false
						current.Status.PendingServices = append(current.Status.PendingServices, "default/concurrent")
						if err := clnt.Status().Update(ctx, current); err != nil {
							return err
						}
					} else {
						changeSpec = false
						current.Generation++
						current.Spec.Services[1].Weight = 9
						if err := clnt.Update(ctx, current); err != nil {
							return err
						}
					}
				}
				return clnt.SubResource(resource).Update(ctx, obj, opts...)
			},
		}).Build()
	recorder := record.NewFakeRecorder(8)
	handler := &EndpointsHandler{Client: clnt, apiReader: clnt, Recorder: recorder}
	notify := func(service string) {
		handler.Create(ctx, event.TypedCreateEvent[client.Object]{
			// Keep Endpoints for backward compatibility coverage.
			Object: &corev1.Endpoints{ObjectMeta: metav1.ObjectMeta{Name: service, Namespace: "default"}}, //nolint:staticcheck
		}, nil)
	}
	check := func(phase string, want ...string) string {
		t.Helper()
		current := &api.LBRegistrar{}
		if err := clnt.Get(ctx, key, current); err != nil {
			t.Fatal(err)
		}
		if current.Status.Phase != phase || !slices.Equal(current.Status.PendingServices, want) {
			t.Fatalf("status = %+v, want %s with %v", current.Status, phase, want)
		}
		if current.Status.ObservedGeneration == nil || *current.Status.ObservedGeneration != generation {
			t.Fatalf("events changed last applied generation %d: %+v", generation, current.Status)
		}
		return current.ResourceVersion
	}

	notify("legacy")
	check(api.PhaseReady)
	notify("first")
	check(api.PhasePending, "default/first")
	select {
	case <-recorder.Events:
	default:
		t.Fatal("persisted status merge did not emit an event")
	}
	failWrite = true
	notify("second")
	check(api.PhasePending, "default/first")
	select {
	case got := <-recorder.Events:
		t.Fatalf("failed status merge emitted a success event: %s", got)
	default:
	}
	failWrite = false
	addConcurrent = true
	notify("second")
	version := check(api.PhasePending, "default/first", "default/concurrent", "default/second")
	notify("second")
	if got := check(api.PhasePending, "default/first", "default/concurrent", "default/second"); got != version {
		t.Errorf("duplicate event changed resource version from %q to %q", version, got)
	}

	nodeHandler := &NodeHandler{Client: clnt, apiReader: clnt, Recorder: recorder}
	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node"}}
	nodeHandler.Delete(ctx, event.TypedDeleteEvent[client.Object]{Object: node}, nil)
	version = check(api.PhasePending)
	notify("first")
	if got := check(api.PhasePending); got != version {
		t.Errorf("Endpoints changed the pending full refresh from version %q to %q", version, got)
	}

	current := &api.LBRegistrar{}
	if err := clnt.Get(ctx, key, current); err != nil {
		t.Fatal(err)
	}
	current.Status.Phase = api.PhaseReady
	if err := clnt.Status().Update(ctx, current); err != nil {
		t.Fatal(err)
	}
	notify("first")
	check(api.PhasePending, "default/first")
	changeSpec = true
	notify("second")
	check(api.PhasePending)
}
