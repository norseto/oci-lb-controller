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
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"

	api "github.com/norseto/oci-lb-controller/api/v1alpha1"
)

var _ = Describe("EndpointsHandler", func() {
	var (
		ctx            context.Context
		scheme         *runtime.Scheme
		recorder       *record.FakeRecorder
		handler        *EndpointsHandler
		testEndpoints  *corev1.Endpoints //nolint:staticcheck
		testRegistrar1 *api.LBRegistrar
		testRegistrar2 *api.LBRegistrar
	)

	BeforeEach(func() {
		ctx = context.Background()
		scheme = runtime.NewScheme()
		Expect(corev1.AddToScheme(scheme)).To(Succeed())
		Expect(api.AddToScheme(scheme)).To(Succeed())

		recorder = record.NewFakeRecorder(10)

		testEndpoints = &corev1.Endpoints{ //nolint:staticcheck
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-service",
				Namespace: "test-ns",
			},
		}

		// LBRegistrar with FilterByEndpoints enabled for the test service
		testRegistrar1 = &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{
				Name: "registrar1",
			},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "lb1",
				BackendSetName: "backend1",
				Service: &api.ServiceSpec{
					Name:              "test-service",
					Namespace:         "test-ns",
					Port:              intstr.FromInt(80),
					FilterByEndpoints: true,
				},
			},
			Status: api.LBRegistrarStatus{
				Phase: api.PhaseReady,
			},
		}

		// LBRegistrar with FilterByEndpoints disabled
		testRegistrar2 = &api.LBRegistrar{
			ObjectMeta: metav1.ObjectMeta{
				Name: "registrar2",
			},
			Spec: api.LBRegistrarSpec{
				LoadBalancerId: "lb2",
				BackendSetName: "backend2",
				Service: &api.ServiceSpec{
					Name:              "test-service",
					Namespace:         "test-ns",
					Port:              intstr.FromInt(80),
					FilterByEndpoints: false,
				},
			},
			Status: api.LBRegistrarStatus{
				Phase: api.PhaseReady,
			},
		}
	})

	Describe("handleEndpointsChange", func() {
		Context("when endpoints change for a service with FilterByEndpoints enabled", func() {
			It("should trigger reconciliation for affected LBRegistrar", func() {
				client := fake.NewClientBuilder().
					WithScheme(scheme).
					WithRuntimeObjects(testRegistrar1, testRegistrar2).
					WithStatusSubresource(&api.LBRegistrar{}).
					Build()

				handler = &EndpointsHandler{
					Client:   client,
					Recorder: recorder,
				}

				handler.handleEndpointsChange(ctx, testEndpoints)

				// Check that registrar1 was updated to Pending phase
				updatedRegistrar1 := &api.LBRegistrar{}
				key1 := types.NamespacedName{Name: testRegistrar1.Name, Namespace: testRegistrar1.Namespace}
				err := client.Get(ctx, key1, updatedRegistrar1)
				Expect(err).NotTo(HaveOccurred())
				Expect(updatedRegistrar1.Status.Phase).To(Equal(api.PhasePending))

				// Check that registrar2 was not affected (FilterByEndpoints is false)
				updatedRegistrar2 := &api.LBRegistrar{}
				key2 := types.NamespacedName{Name: testRegistrar2.Name, Namespace: testRegistrar2.Namespace}
				err = client.Get(ctx, key2, updatedRegistrar2)
				Expect(err).NotTo(HaveOccurred())
				Expect(updatedRegistrar2.Status.Phase).To(Equal(api.PhaseReady))

				// Check that an event was recorded
				Eventually(recorder.Events).Should(Receive(ContainSubstring("EndpointsChanged")))
			})
		})

		Context("when endpoints change for a different service", func() {
			It("should not affect any LBRegistrar", func() {
				differentEndpoints := &corev1.Endpoints{ //nolint:staticcheck
					ObjectMeta: metav1.ObjectMeta{
						Name:      "different-service",
						Namespace: "test-ns",
					},
				}

				client := fake.NewClientBuilder().
					WithScheme(scheme).
					WithRuntimeObjects(testRegistrar1, testRegistrar2).
					WithStatusSubresource(&api.LBRegistrar{}).
					Build()

				handler = &EndpointsHandler{
					Client:   client,
					Recorder: recorder,
				}

				handler.handleEndpointsChange(ctx, differentEndpoints)

				// Check that both registrars remain unchanged
				updatedRegistrar1 := &api.LBRegistrar{}
				key1 := types.NamespacedName{Name: testRegistrar1.Name, Namespace: testRegistrar1.Namespace}
				err := client.Get(ctx, key1, updatedRegistrar1)
				Expect(err).NotTo(HaveOccurred())
				Expect(updatedRegistrar1.Status.Phase).To(Equal(api.PhaseReady))

				updatedRegistrar2 := &api.LBRegistrar{}
				key2 := types.NamespacedName{Name: testRegistrar2.Name, Namespace: testRegistrar2.Namespace}
				err = client.Get(ctx, key2, updatedRegistrar2)
				Expect(err).NotTo(HaveOccurred())
				Expect(updatedRegistrar2.Status.Phase).To(Equal(api.PhaseReady))
			})
		})

		Context("when LBRegistrar is already in Pending phase", func() {
			It("should not update status again", func() {
				testRegistrar1.Status.Phase = api.PhasePending

				client := fake.NewClientBuilder().
					WithScheme(scheme).
					WithRuntimeObjects(testRegistrar1).
					WithStatusSubresource(&api.LBRegistrar{}).
					Build()

				handler = &EndpointsHandler{
					Client:   client,
					Recorder: recorder,
				}

				handler.handleEndpointsChange(ctx, testEndpoints)

				// Check that the phase remains Pending
				updatedRegistrar := &api.LBRegistrar{}
				key := types.NamespacedName{Name: testRegistrar1.Name, Namespace: testRegistrar1.Namespace}
				err := client.Get(ctx, key, updatedRegistrar)
				Expect(err).NotTo(HaveOccurred())
				Expect(updatedRegistrar.Status.Phase).To(Equal(api.PhasePending))
			})
		})
	})

	Describe("Event handlers", func() {
		var testClient client.Client

		BeforeEach(func() {
			testClient = fake.NewClientBuilder().
				WithScheme(scheme).
				WithRuntimeObjects(testRegistrar1).
				WithStatusSubresource(&api.LBRegistrar{}).
				Build()

			handler = &EndpointsHandler{
				Client:   testClient,
				Recorder: recorder,
			}
		})

		It("should handle endpoints changes directly", func() {
			// Test the handleEndpointsChange method directly
			handler.handleEndpointsChange(ctx, testEndpoints)

			// Verify the registrar was updated
			updatedRegistrar := &api.LBRegistrar{}
			key := types.NamespacedName{Name: testRegistrar1.Name, Namespace: testRegistrar1.Namespace}
			err := testClient.Get(ctx, key, updatedRegistrar)
			Expect(err).NotTo(HaveOccurred())
			Expect(updatedRegistrar.Status.Phase).To(Equal(api.PhasePending))
		})
	})
})

func TestEndpointsHandlerEvents(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add core scheme: %v", err)
	}
	if err := api.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add api scheme: %v", err)
	}

	handler := &EndpointsHandler{
		Client:   fake.NewClientBuilder().WithScheme(scheme).Build(),
		Recorder: record.NewFakeRecorder(1),
	}

	ctx := context.Background()
	ep := &corev1.Endpoints{ //nolint:staticcheck // keep Endpoints for backward-compat coverage
		ObjectMeta: metav1.ObjectMeta{Name: "svc", Namespace: "default"},
	}

	handler.Create(ctx, event.TypedCreateEvent[client.Object]{Object: ep}, nil)
	handler.Update(ctx, event.TypedUpdateEvent[client.Object]{ObjectOld: ep, ObjectNew: ep}, nil)
	handler.Delete(ctx, event.TypedDeleteEvent[client.Object]{Object: ep}, nil)
	handler.Generic(ctx, event.TypedGenericEvent[client.Object]{Object: ep}, nil)
}

func TestEndpointsHandlerUpdateFiltersEffectiveMembership(t *testing.T) {
	ctx := context.Background()
	registrar := &api.LBRegistrar{
		ObjectMeta: metav1.ObjectMeta{Name: "registrar"},
		Spec: api.LBRegistrarSpec{Service: &api.ServiceSpec{
			Name: "svc", Namespace: "default", Port: intstr.FromInt(80), FilterByEndpoints: true,
		}},
		Status: api.LBRegistrarStatus{Phase: api.PhaseReady},
	}
	// Keep Endpoints for backward compatibility coverage.
	old := &corev1.Endpoints{ //nolint:staticcheck
		ObjectMeta: metav1.ObjectMeta{Name: "svc", Namespace: "default", ResourceVersion: "1"},
		Subsets: []corev1.EndpointSubset{{ //nolint:staticcheck
			Addresses: []corev1.EndpointAddress{{IP: "10.0.0.1"}, {IP: "10.0.0.2"}},
			Ports: []corev1.EndpointPort{
				{Name: "http", Port: 80, Protocol: corev1.ProtocolTCP},
				{Name: "https", Port: 443, Protocol: corev1.ProtocolTCP},
			},
		}},
	}
	metadataOnly := old.DeepCopy()
	metadataOnly.ResourceVersion = "2"
	metadataOnly.Labels = map[string]string{"changed": "true"}
	reordered := metadataOnly.DeepCopy()
	reordered.ResourceVersion = "3"
	addresses := reordered.Subsets[0].Addresses
	addresses[0], addresses[1] = addresses[1], addresses[0]
	reordered.Subsets[0].Addresses = append(addresses, addresses[0])
	reordered.Subsets[0].NotReadyAddresses = []corev1.EndpointAddress{{IP: "10.0.0.9"}}
	ports := reordered.Subsets[0].Ports
	reordered.Subsets[0].Ports = []corev1.EndpointPort{ports[1], ports[0], ports[1]}
	changed := reordered.DeepCopy()
	changed.ResourceVersion = "4"
	changed.Subsets[0].Addresses = changed.Subsets[0].Addresses[1:2]
	renamed := old.DeepCopy()
	renamed.ResourceVersion = "2"
	renamed.Subsets[0].Ports[0].Name = "new-name"
	reprotocol := old.DeepCopy()
	reprotocol.ResourceVersion = "2"
	reprotocol.Subsets[0].Ports[0].Protocol = corev1.ProtocolUDP

	for _, tc := range []struct {
		name     string
		old, new client.Object
		phase    string
	}{
		{"metadata only", old, metadataOnly, api.PhaseReady},
		{"equivalent ready IPs and ports", metadataOnly, reordered, api.PhaseReady},
		{"removed ready IP", reordered, changed, api.PhasePending},
		{"renamed port", old, renamed, api.PhasePending},
		{"changed port protocol", old, reprotocol, api.PhasePending},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clnt := fake.NewClientBuilder().WithScheme(setupScheme(t)).
				WithObjects(registrar.DeepCopy()).WithStatusSubresource(registrar).Build()
			handler := &EndpointsHandler{Client: clnt, Recorder: record.NewFakeRecorder(1)}
			current := &api.LBRegistrar{}
			key := client.ObjectKeyFromObject(registrar)
			if err := clnt.Get(ctx, key, current); err != nil {
				t.Fatal(err)
			}
			handler.Update(ctx, event.TypedUpdateEvent[client.Object]{ObjectOld: tc.old, ObjectNew: tc.new}, nil)
			var updated api.LBRegistrar
			if err := clnt.Get(ctx, key, &updated); err != nil {
				t.Fatal(err)
			}
			if updated.Status.Phase != tc.phase {
				t.Errorf("phase after Endpoints update = %q, want %q", updated.Status.Phase, tc.phase)
			}
			if tc.phase == api.PhaseReady && updated.ResourceVersion != current.ResourceVersion {
				t.Errorf("equivalent Endpoints update changed registrar version from %q to %q", current.ResourceVersion, updated.ResourceVersion)
			}
		})
	}
}
