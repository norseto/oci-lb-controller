/*
GNU GENERAL PUBLIC LICENSE
Version 3, 29 June 2007

Copyright (c) 2024-25 Norihiro Seto

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.

For the full license text, please visit: https://www.gnu.org/licenses/gpl-3.0.txt
*/

package controller

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/oracle/oci-go-sdk/v65/common"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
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

func TestLBRegistrarReconciler_Reconcile(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = api.AddToScheme(scheme)

	baseRegistrar := func() *api.LBRegistrar {
		return &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{Name: "test", Namespace: "default"},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "lb",
				BackendSetName: "bs",
				ApiKey: api.ApiKeySpec{
					PrivateKey: api.PrivateKeySpec{
						Namespace: "default",
						SecretKeyRef: corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "secret"},
							Key:                  "key",
						},
					},
				},
			},
		}
	}

	t.Run("New to Pending", func(t *testing.T) {
		g := NewWithT(t)
		registrar := baseRegistrar()
		registrar.Generation = 2
		registrar.Status.Phase = api.PhaseNew
		registrar.Status.PendingServices = []string{"default/svc"}
		registrar.Spec.Service = &api.ServiceSpec{
			Name: "svc", Namespace: "default", Port: intstr.FromInt(80), FilterByEndpoints: true,
		}
		service := &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: "svc", Namespace: "default"},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{Port: 80, NodePort: 30080}},
			},
		}
		// Keep Endpoints for backward compatibility coverage.
		endpoints := &corev1.Endpoints{ObjectMeta: service.ObjectMeta} //nolint:staticcheck
		c := fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(registrar, service, endpoints).
			WithStatusSubresource(&api.LBRegistrar{}).Build()
		r := &LBRegistrarReconciler{Client: c, Scheme: scheme, Recorder: record.NewFakeRecorder(10)}
		ctx := context.Background()
		key := client.ObjectKeyFromObject(registrar)
		nodeHandler := &NodeHandler{Client: c, Recorder: r.Recorder}
		nodeHandler.Create(ctx, event.TypedCreateEvent[client.Object]{Object: &corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: "node"},
		}}, nil)
		endpointsHandler := &EndpointsHandler{Client: c, Recorder: r.Recorder}
		endpointsHandler.Create(ctx, event.TypedCreateEvent[client.Object]{Object: endpoints}, nil)
		g.Expect(c.Get(ctx, key, registrar)).To(Succeed())
		g.Expect(registrar.Status.Phase).To(Equal(api.PhaseNew))
		g.Expect(registrar.Status.ObservedGeneration).To(BeNil())

		originalProvider, originalGet, originalRegister := getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc
		t.Cleanup(func() {
			getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc = originalProvider, originalGet, originalRegister
		})
		getConfigurationProviderFunc = func(context.Context, client.Client, *api.LBRegistrar) (common.ConfigurationProvider, error) {
			return nil, nil
		}
		var preflight, registrations []string
		getBackendSetFunc = func(_ context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec) ([]*models.LoadBalanceTarget, error) {
			preflight = append(preflight, spec.BackendSetName)
			return nil, nil
		}
		registerBackendsFunc = func(_ context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec, _ *corev1.NodeList) error {
			registrations = append(registrations, spec.BackendSetName)
			return nil
		}
		for _, phase := range []string{api.PhasePending, api.PhaseRegistering, api.PhaseReady} {
			if _, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key}); err != nil {
				t.Fatal(err)
			}
			current := &api.LBRegistrar{}
			if err := c.Get(ctx, key, current); err != nil {
				t.Fatal(err)
			}
			if current.Status.Phase != phase || len(current.Status.PendingServices) != 0 {
				t.Fatalf("initial refresh status = %+v, want %s with no selection", current.Status, phase)
			}
			if phase != api.PhaseReady && current.Status.ObservedGeneration != nil {
				t.Fatalf("generation recorded before initial registration: %+v", current.Status)
			}
			if phase == api.PhaseReady &&
				(current.Status.ObservedGeneration == nil || *current.Status.ObservedGeneration != current.Generation) {
				t.Fatalf("initial registration did not record generation %d: %+v", current.Generation, current.Status)
			}
		}
		g.Expect(preflight).To(Equal([]string{"bs"}))
		g.Expect(registrations).To(Equal([]string{"bs"}))
	})

	checkSecretError := func(t *testing.T, phase string) {
		registrar := baseRegistrar()
		generation := int64(4)
		registrar.Generation = generation
		registrar.Status.Phase = phase
		registrar.Status.PendingServices = []string{"default/svc"}
		registrar.Status.ObservedGeneration = &generation
		client := fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(registrar).
			WithStatusSubresource(&api.LBRegistrar{}).Build()
		recorder := record.NewFakeRecorder(10)
		reconciler := &LBRegistrarReconciler{Client: client, Scheme: scheme, Recorder: recorder}

		_, err := reconciler.Reconcile(context.Background(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: "test", Namespace: "default"},
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}

		updated := &api.LBRegistrar{}
		_ = client.Get(context.Background(), types.NamespacedName{Name: "test", Namespace: "default"}, updated)
		if updated.Status.Phase != api.PhasePending {
			t.Fatalf("expected phase Pending, got %s", updated.Status.Phase)
		}
		if !slices.Equal(updated.Status.PendingServices, []string{"default/svc"}) ||
			updated.Status.ObservedGeneration == nil || *updated.Status.ObservedGeneration != generation {
			t.Fatalf("configuration error altered persisted work: %+v", updated.Status)
		}

		select {
		case e := <-recorder.Events:
			if !strings.Contains(e, "unable to create configuration provider") {
				t.Fatalf("unexpected event %s", e)
			}
		default:
			t.Fatalf("expected event not recorded")
		}
	}

	t.Run("Pending secret retrieval error", func(t *testing.T) {
		checkSecretError(t, api.PhasePending)
	})

	t.Run("Registering configuration provider error", func(t *testing.T) {
		checkSecretError(t, api.PhaseRegistering)
	})

	t.Run("Registering register failure requeues", func(t *testing.T) {
		registrar := baseRegistrar()
		generation := int64(4)
		registrar.Generation = generation
		registrar.Status.Phase = api.PhaseRegistering
		registrar.Status.PendingServices = []string{"default/svc"}
		registrar.Status.ObservedGeneration = &generation
		registrar.Spec.Service = &api.ServiceSpec{
			Namespace:         "default",
			Name:              "svc",
			Port:              intstr.FromInt(80),
			FilterByEndpoints: true,
		}
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "secret", Namespace: "default"},
			Data:       map[string][]byte{"key": []byte("value")},
		}
		service := &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: "svc", Namespace: "default"},
			Spec: corev1.ServiceSpec{
				Type:  corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{{Port: 80, NodePort: 30080}},
			},
		}
		c := fake.NewClientBuilder().WithScheme(scheme).
			WithObjects(registrar, secret, service).
			WithStatusSubresource(&api.LBRegistrar{}).Build()
		recorder := record.NewFakeRecorder(10)
		r := &LBRegistrarReconciler{Client: c, Scheme: scheme, Recorder: recorder}

		result, err := r.Reconcile(
			context.Background(),
			ctrl.Request{
				NamespacedName: types.NamespacedName{Name: "test", Namespace: "default"},
			},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.RequeueAfter != 90*time.Second {
			t.Fatalf("expected RequeueAfter 90s, got %v", result.RequeueAfter)
		}
		updated := &api.LBRegistrar{}
		_ = c.Get(context.Background(), types.NamespacedName{Name: "test", Namespace: "default"}, updated)
		if updated.Status.Phase != api.PhaseRegistering || !slices.Equal(updated.Status.PendingServices, []string{"default/svc"}) ||
			updated.Status.ObservedGeneration == nil || *updated.Status.ObservedGeneration != generation {
			t.Fatalf("expected Registering with the same selection, got %+v", updated.Status)
		}
		select {
		case e := <-recorder.Events:
			if !strings.Contains(e, "unable to register backends") {
				t.Fatalf("unexpected event %s", e)
			}
		default:
			t.Fatalf("expected event not recorded")
		}
	})
}

func TestLBRegistrarReconcilerPreservesPendingWork(t *testing.T) {
	for _, tc := range []struct {
		name         string
		selection    []string
		during       string
		wantPhase    string
		wantServices []string
	}{
		{"second service arrives", []string{"default/one"}, "two", api.PhasePending, []string{"default/one", "default/two"}},
		{"same service arrives", []string{"default/one"}, "one", api.PhasePending, []string{"default/one"}},
		{"node promotes to full", []string{"default/one"}, "node", api.PhasePending, nil},
		{"full refresh stays full", nil, "two", api.PhasePending, nil},
		{"status write fails", []string{"default/one"}, "failed status", api.PhaseRegistering, []string{"default/one"}},
		{"registration failure retains selection", []string{"default/two"}, "failed registration", api.PhaseRegistering, []string{"default/two"}},
		{"success consumes selection", []string{"default/one"}, "", api.PhaseReady, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			generation := int64(3)
			registrar := &api.LBRegistrar{
				ObjectMeta: metav1.ObjectMeta{Name: "registrar", Generation: generation},
				Spec: api.LBRegistrarSpec{
					LoadBalancerId: "lb",
					BackendSetName: "default",
					Services: []api.ServiceSpec{
						{Name: "one", Namespace: "default", Port: intstr.FromInt(80), FilterByEndpoints: true},
						{Name: "two", Namespace: "default", Port: intstr.FromInt(80), FilterByEndpoints: true, BackendSetName: "other"},
					},
				},
				Status: api.LBRegistrarStatus{Phase: api.PhaseRegistering, PendingServices: tc.selection, ObservedGeneration: &generation},
			}
			objects := []client.Object{registrar}
			for _, svc := range registrar.Spec.Services {
				metadata := metav1.ObjectMeta{Name: svc.Name, Namespace: svc.Namespace}
				objects = append(objects, &corev1.Service{
					ObjectMeta: metadata,
					Spec: corev1.ServiceSpec{
						Type:  corev1.ServiceTypeNodePort,
						Ports: []corev1.ServicePort{{Port: 80, NodePort: 30080}},
					},
				})
				// Keep Endpoints for backward compatibility coverage.
				objects = append(objects, &corev1.Endpoints{ObjectMeta: metadata}) //nolint:staticcheck
			}
			statusErr := errors.New("status persistence unavailable")
			failStatus := tc.during == "failed status"
			clnt := fake.NewClientBuilder().WithScheme(setupScheme(t)).
				WithObjects(objects...).WithStatusSubresource(registrar).
				WithInterceptorFuncs(interceptor.Funcs{
					SubResourceUpdate: func(
						ctx context.Context, clnt client.Client, name string, obj client.Object,
						opts ...client.SubResourceUpdateOption,
					) error {
						if failStatus {
							return statusErr
						}
						return clnt.SubResource(name).Update(ctx, obj, opts...)
					},
				}).Build()
			recorder := record.NewFakeRecorder(10)
			r := &LBRegistrarReconciler{Client: clnt, Recorder: recorder}
			originalProvider, originalGet, originalRegister := getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc
			t.Cleanup(func() {
				getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc = originalProvider, originalGet, originalRegister
			})
			getConfigurationProviderFunc = func(context.Context, client.Client, *api.LBRegistrar) (common.ConfigurationProvider, error) {
				return nil, nil
			}
			getBackendSetFunc = func(
				context.Context, common.ConfigurationProvider, api.LBRegistrarSpec,
			) ([]*models.LoadBalanceTarget, error) {
				return nil, nil
			}
			var calls []string
			registerBackendsFunc = func(
				ctx context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec, _ *corev1.NodeList,
			) error {
				calls = append(calls, spec.Service.Name)
				if len(calls) != 1 {
					return nil
				}
				switch tc.during {
				case "failed registration":
					return errors.New("registration failed")
				case "node":
					handler := &NodeHandler{Client: clnt, Recorder: recorder}
					node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node"}}
					handler.Create(ctx, event.TypedCreateEvent[client.Object]{Object: node}, nil)
				case "one", "two":
					handler := &EndpointsHandler{Client: clnt, Recorder: recorder}
					handler.Create(ctx, event.TypedCreateEvent[client.Object]{
						// Keep Endpoints for backward compatibility coverage.
						Object: &corev1.Endpoints{ObjectMeta: metav1.ObjectMeta{Name: tc.during, Namespace: "default"}}, //nolint:staticcheck
					}, nil)
				}
				return nil
			}

			req := ctrl.Request{NamespacedName: client.ObjectKeyFromObject(registrar)}
			result, err := r.Reconcile(ctx, req)
			var wantResult ctrl.Result
			if tc.during == "failed registration" {
				wantResult.RequeueAfter = 90 * time.Second
			}
			if result != wantResult {
				t.Errorf("result = %+v, want %+v", result, wantResult)
			}
			switch tc.during {
			case "failed status":
				if !errors.Is(err, statusErr) {
					t.Fatalf("error = %v, want %v", err, statusErr)
				}
			case "", "failed registration":
				if err != nil {
					t.Fatal(err)
				}
			default:
				if !apierrors.IsConflict(err) {
					t.Fatalf("error = %v, want a version conflict", err)
				}
			}
			check := func(phase string, services []string) {
				t.Helper()
				if err := clnt.Get(ctx, req.NamespacedName, registrar); err != nil {
					t.Fatal(err)
				}
				if registrar.Status.Phase != phase || !slices.Equal(registrar.Status.PendingServices, services) ||
					registrar.Status.ObservedGeneration == nil || *registrar.Status.ObservedGeneration != generation {
					t.Fatalf("status = %+v, want %s with %v", registrar.Status, phase, services)
				}
			}
			check(tc.wantPhase, tc.wantServices)
			if tc.wantPhase == api.PhaseReady {
				return
			}

			failStatus = false
			oldCallCount := len(calls)
			for range 2 {
				if _, err := r.Reconcile(ctx, req); err != nil {
					t.Fatal(err)
				}
			}
			check(api.PhaseReady, nil)
			var wantCalls []string
			for _, service := range []string{"one", "two"} {
				if len(tc.wantServices) == 0 || slices.Contains(tc.wantServices, "default/"+service) {
					wantCalls = append(wantCalls, service)
				}
			}
			if got := calls[oldCallCount:]; !slices.Equal(got, wantCalls) {
				t.Errorf("registrations on retry = %v, want %v", got, wantCalls)
			}
		})
	}
}

func TestLBRegistrarReconcilerPromotesStaleSelection(t *testing.T) {
	for _, tc := range []struct {
		name             string
		phase            string
		updateAt         string
		disableFilter    bool
		failPromotion    bool
		failRegistration bool
	}{
		{name: "legacy pending", phase: api.PhasePending},
		{name: "legacy registering", phase: api.PhaseRegistering},
		{name: "weight changes before registering", phase: api.PhaseRegistering, updateAt: "before"},
		{name: "filter disabled before registering", phase: api.PhaseRegistering, updateAt: "before", disableFilter: true},
		{name: "spec changes during pending preflight", phase: api.PhasePending, updateAt: "preflight"},
		{name: "spec changes during registration", phase: api.PhaseRegistering, updateAt: "register"},
		{name: "failed promotion and registration can retry", phase: api.PhaseRegistering, updateAt: "before",
			failPromotion: true, failRegistration: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			ctx := context.Background()
			appliedGeneration := int64(7)
			selected := []string{"default/one"}
			registrar := &api.LBRegistrar{
				ObjectMeta: metav1.ObjectMeta{Name: "registrar", Generation: appliedGeneration},
				Spec: api.LBRegistrarSpec{
					LoadBalancerId: "lb",
					BackendSetName: "default",
					Services: []api.ServiceSpec{
						{Name: "one", Namespace: "default", Port: intstr.FromInt(80), Weight: 2, FilterByEndpoints: true},
						{Name: "two", Namespace: "default", Port: intstr.FromInt(80), Weight: 3, BackendSetName: "other"},
					},
				},
				Status: api.LBRegistrarStatus{Phase: tc.phase, PendingServices: selected},
			}
			if tc.updateAt != "" {
				registrar.Status.ObservedGeneration = &appliedGeneration
			}
			// Keep Endpoints for backward compatibility coverage.
			endpoints := &corev1.Endpoints{ //nolint:staticcheck
				ObjectMeta: metav1.ObjectMeta{Name: "one", Namespace: "default"},
				Subsets: []corev1.EndpointSubset{{ //nolint:staticcheck
					Addresses: []corev1.EndpointAddress{{IP: "10.0.0.1"}},
				}},
			}
			objects := []client.Object{registrar, endpoints,
				&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-a"}},
				&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-b"}},
				&corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{Name: "pod", Namespace: "default"},
					Spec:       corev1.PodSpec{NodeName: "node-a"},
					Status:     corev1.PodStatus{PodIP: "10.0.0.1"},
				},
			}
			for i, service := range registrar.Spec.Services {
				objects = append(objects, &corev1.Service{
					ObjectMeta: metav1.ObjectMeta{Name: service.Name, Namespace: service.Namespace},
					Spec: corev1.ServiceSpec{
						Type:  corev1.ServiceTypeNodePort,
						Ports: []corev1.ServicePort{{Port: 80, NodePort: 30080 + int32(i)}},
					},
				})
			}
			key := client.ObjectKeyFromObject(registrar)
			statusErr := errors.New("status persistence unavailable")
			failStatus := tc.failPromotion
			clnt := fake.NewClientBuilder().WithScheme(setupScheme(t)).
				WithObjects(objects...).WithStatusSubresource(registrar).
				WithInterceptorFuncs(interceptor.Funcs{
					SubResourceUpdate: func(
						ctx context.Context, clnt client.Client, name string, obj client.Object, opts ...client.SubResourceUpdateOption,
					) error {
						if failStatus {
							return statusErr
						}
						return clnt.SubResource(name).Update(ctx, obj, opts...)
					},
				}).Build()
			updateSpec := func() {
				t.Helper()
				current := &api.LBRegistrar{}
				g.Expect(clnt.Get(ctx, key, current)).To(Succeed())
				if tc.disableFilter {
					current.Spec.Services[0].FilterByEndpoints = false
				} else {
					current.Spec.Services[1].Weight = 9
				}
				current.Generation++
				g.Expect(clnt.Update(ctx, current)).To(Succeed())
			}
			if tc.updateAt == "before" {
				updateSpec()
			}

			originalProvider, originalGet, originalRegister := getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc
			t.Cleanup(func() {
				getConfigurationProviderFunc, getBackendSetFunc, registerBackendsFunc = originalProvider, originalGet, originalRegister
			})
			var configCalls, preflightCalls int
			getConfigurationProviderFunc = func(context.Context, client.Client, *api.LBRegistrar) (common.ConfigurationProvider, error) {
				configCalls++
				return nil, nil
			}
			getBackendSetFunc = func(
				_ context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec,
			) ([]*models.LoadBalanceTarget, error) {
				preflightCalls++
				g.Expect(spec.BackendSetName).To(Equal("default"), "preflight backend set")
				if preflightCalls == 1 && tc.updateAt == "preflight" {
					updateSpec()
				}
				return nil, nil
			}
			type registration struct {
				backend string
				port    int
				weight  int
				nodes   string
			}
			var calls []registration
			failRegistration := tc.failRegistration
			registerBackendsFunc = func(
				_ context.Context, _ common.ConfigurationProvider, spec api.LBRegistrarSpec, nodes *corev1.NodeList,
			) error {
				names := make([]string, 0, len(nodes.Items))
				for _, node := range nodes.Items {
					names = append(names, node.Name)
				}
				slices.Sort(names)
				calls = append(calls, registration{spec.BackendSetName, spec.NodePort, spec.Weight, strings.Join(names, ",")})
				if len(calls) == 1 && tc.updateAt == "register" {
					updateSpec()
				}
				if failRegistration {
					failRegistration = false
					return errors.New("registration failed after promotion")
				}
				return nil
			}

			recorder := record.NewFakeRecorder(8)
			r := &LBRegistrarReconciler{Client: clnt, Recorder: recorder}
			step := func() (ctrl.Result, error) {
				return r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			}
			check := func(phase string, pending []string, observed *int64) {
				t.Helper()
				stored := &api.LBRegistrar{}
				g.Expect(clnt.Get(ctx, key, stored)).To(Succeed())
				g.Expect(stored.Status.Phase).To(Equal(phase))
				g.Expect(stored.Status.PendingServices).To(Equal(pending))
				g.Expect(stored.Status.ObservedGeneration).To(Equal(observed))
			}
			if tc.updateAt == "preflight" || tc.updateAt == "register" {
				_, err := step()
				g.Expect(apierrors.IsConflict(err)).To(BeTrue(), "in-flight work must conflict, got %v", err)
				check(tc.phase, selected, &appliedGeneration)
				if tc.updateAt == "register" {
					g.Expect(calls).To(Equal([]registration{{"default", 30080, 2, "node-a"}}), "only the selected group before the conflict")
				}
			}
			wantCallCount, wantPreflights, wantConfigCalls := len(calls), preflightCalls, configCalls
			if tc.failPromotion {
				_, err := step()
				g.Expect(errors.Is(err, statusErr)).To(BeTrue(), "promotion must return the status error, got %v", err)
				check(tc.phase, selected, &appliedGeneration)
				failStatus = false
			}
			_, err := step()
			g.Expect(err).NotTo(HaveOccurred())
			check(api.PhasePending, nil, registrar.Status.ObservedGeneration)
			g.Expect(calls).To(HaveLen(wantCallCount), "promotion must not start registration")
			g.Expect(preflightCalls).To(Equal(wantPreflights), "promotion must not start preflight")
			g.Expect(configCalls).To(Equal(wantConfigCalls), "promotion must not create a provider")

			handler := &EndpointsHandler{Client: clnt, Recorder: recorder}
			handler.Create(ctx, event.TypedCreateEvent[client.Object]{Object: endpoints}, nil)
			check(api.PhasePending, nil, registrar.Status.ObservedGeneration)
			_, err = step()
			g.Expect(err).NotTo(HaveOccurred())
			check(api.PhaseRegistering, nil, registrar.Status.ObservedGeneration)
			if tc.failRegistration {
				result, err := step()
				g.Expect(err).NotTo(HaveOccurred())
				g.Expect(result.RequeueAfter).To(Equal(90 * time.Second))
				check(api.PhaseRegistering, nil, registrar.Status.ObservedGeneration)
				wantCallCount++
			}
			_, err = step()
			g.Expect(err).NotTo(HaveOccurred())
			latestGeneration := appliedGeneration
			secondWeight := 3
			if tc.updateAt != "" {
				latestGeneration++
				if !tc.disableFilter {
					secondWeight = 9
				}
			}
			check(api.PhaseReady, nil, &latestGeneration)
			firstNodes := "node-a"
			if tc.disableFilter {
				firstNodes = "node-a,node-b"
			}
			wantCalls := []registration{{"default", 30080, 2, firstNodes}, {"other", 30081, secondWeight, "node-a,node-b"}}
			g.Expect(preflightCalls).To(Equal(wantPreflights + 1))
			g.Expect(calls).To(HaveLen(wantCallCount + len(wantCalls)))
			g.Expect(calls[wantCallCount:]).To(Equal(wantCalls))
		})
	}
}

var _ = Describe("LBRegistrar selection status", func() {
	It("round trips selection status and advances generation only for spec updates", func() {
		ctx := context.Background()
		registrar := &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{Name: "pending-selection-round-trip"},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "ocid1.loadbalancer.oc1..example",
				BackendSetName: "backend",
				NodePort:       30080,
				ApiKey: api.ApiKeySpec{
					User: "user", Fingerprint: "fingerprint", Tenancy: "tenancy", Region: "region",
					PrivateKey: api.PrivateKeySpec{
						Namespace: "default",
						SecretKeyRef: corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "example"},
							Key:                  "key",
						},
					},
				},
			},
		}
		Expect(k8sClient.Create(ctx, registrar)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, registrar)).To(Succeed()) })
		key := client.ObjectKeyFromObject(registrar)
		current := &api.LBRegistrar{}
		Expect(k8sClient.Get(ctx, key, current)).To(Succeed())
		Expect(current.Status.PendingServices).To(BeEmpty())
		Expect(current.Status.ObservedGeneration).To(BeNil())
		initialGeneration := current.Generation
		Expect(initialGeneration > 0).To(BeTrue())
		current.Status = api.LBRegistrarStatus{
			Phase: api.PhasePending, PendingServices: []string{"default/one", "default/two"}, ObservedGeneration: &initialGeneration,
		}
		Expect(k8sClient.Status().Update(ctx, current)).To(Succeed())
		stored := &api.LBRegistrar{}
		Expect(k8sClient.Get(ctx, key, stored)).To(Succeed())
		Expect(stored.Status).To(Equal(current.Status))
		Expect(stored.Generation).To(Equal(initialGeneration))

		stored.Annotations = map[string]string{"example.test/updated": "true"}
		Expect(k8sClient.Update(ctx, stored)).To(Succeed())
		Expect(stored.Generation).To(Equal(initialGeneration))

		stored.Spec.NodePort = 30081
		Expect(k8sClient.Update(ctx, stored)).To(Succeed())
		Expect(stored.Generation).To(Equal(initialGeneration + 1))
		Expect(stored.Status.ObservedGeneration).To(Equal(&initialGeneration))

		latestGeneration := stored.Generation
		stored.Status = api.LBRegistrarStatus{Phase: api.PhaseReady, ObservedGeneration: &latestGeneration}
		Expect(k8sClient.Status().Update(ctx, stored)).To(Succeed())
		applied := &api.LBRegistrar{}
		Expect(k8sClient.Get(ctx, key, applied)).To(Succeed())
		Expect(applied.Status).To(Equal(stored.Status))
		Expect(applied.Generation).To(Equal(latestGeneration))
	})
})
