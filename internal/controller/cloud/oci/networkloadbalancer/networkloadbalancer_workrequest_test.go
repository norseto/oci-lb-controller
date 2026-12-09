package networkloadbalancer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/oracle/oci-go-sdk/v65/common"
	ocilb "github.com/oracle/oci-go-sdk/v65/networkloadbalancer"
	corev1 "k8s.io/api/core/v1"

	api "github.com/norseto/oci-lb-controller/api/v1alpha1"
)

type fakeNLBClient struct {
	statuses     []ocilb.OperationStatusEnum
	idx          int
	workRequests int
}

func (f *fakeNLBClient) GetBackendSet(
	ctx context.Context,
	req ocilb.GetBackendSetRequest,
) (ocilb.GetBackendSetResponse, error) {
	return ocilb.GetBackendSetResponse{}, nil
}

func (f *fakeNLBClient) UpdateBackendSet(
	ctx context.Context,
	req ocilb.UpdateBackendSetRequest,
) (ocilb.UpdateBackendSetResponse, error) {
	return ocilb.UpdateBackendSetResponse{}, nil
}

func (f *fakeNLBClient) GetWorkRequest(
	ctx context.Context,
	req ocilb.GetWorkRequestRequest,
) (ocilb.GetWorkRequestResponse, error) {
	f.workRequests++
	status := f.statuses[f.idx]
	if f.idx < len(f.statuses)-1 {
		f.idx++
	}
	return ocilb.GetWorkRequestResponse{WorkRequest: ocilb.WorkRequest{Status: status}}, nil
}

func TestWaitForWorkRequestCompletion(t *testing.T) {
	orig := newNLBClient
	origAttempts := workRequestMaxAttempts
	origWait := workRequestWait
	defer func() {
		newNLBClient = orig
		workRequestMaxAttempts = origAttempts
		workRequestWait = origWait
	}()
	workRequestMaxAttempts = 5
	workRequestWait = func(d time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() { ch <- time.Time{} }()
		return ch
	}
	cases := []struct {
		name     string
		statuses []ocilb.OperationStatusEnum
		makeCtx  func() (context.Context, context.CancelFunc)
		wantErr  bool
	}{
		{
			name:     "Succeeded",
			statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusSucceeded},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.Background(), func() {}
			},
		},
		{
			name:     "Failed",
			statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusFailed},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.Background(), func() {}
			},
			wantErr: true,
		},
		{
			name:     "Canceled",
			statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusCanceled},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.Background(), func() {}
			},
			wantErr: true,
		},
		{
			name: "InProgress",
			statuses: []ocilb.OperationStatusEnum{
				ocilb.OperationStatusInProgress,
				ocilb.OperationStatusSucceeded,
			},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.Background(), func() {}
			},
		},
		{
			name: "Accepted",
			statuses: []ocilb.OperationStatusEnum{
				ocilb.OperationStatusAccepted,
				ocilb.OperationStatusSucceeded,
			},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.Background(), func() {}
			},
		},
		{
			name: "Unknown",
			statuses: []ocilb.OperationStatusEnum{
				ocilb.OperationStatusEnum("UNKNOWN"),
				ocilb.OperationStatusSucceeded,
			},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.Background(), func() {}
			},
		},
		{
			name:     "ContextCanceled",
			statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusInProgress},
			makeCtx: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				time.AfterFunc(100*time.Millisecond, cancel)
				return ctx, cancel
			},
			wantErr: true,
		},
		{
			name:     "ContextTimeout",
			statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusInProgress},
			makeCtx: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 100*time.Millisecond)
			},
			wantErr: true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeNLBClient{statuses: tt.statuses}
			newNLBClient = func(provider common.ConfigurationProvider) (NetworkLoadBalancerClient, error) {
				return fake, nil
			}
			ctx, cancel := tt.makeCtx()
			defer cancel()
			client, _ := newNLBClient(nil)
			err := waitForWorkRequestCompletion(ctx, client, common.String("wr"))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

type fullFakeClient struct {
	getResp   ocilb.GetBackendSetResponse
	getErr    error
	updateReq *ocilb.UpdateBackendSetRequest
	updateErr error
	fakeNLBClient
}

func (f *fullFakeClient) GetBackendSet(
	ctx context.Context,
	req ocilb.GetBackendSetRequest,
) (ocilb.GetBackendSetResponse, error) {
	if f.getErr != nil {
		return ocilb.GetBackendSetResponse{}, f.getErr
	}
	return f.getResp, nil
}

func (f *fullFakeClient) UpdateBackendSet(
	ctx context.Context,
	req ocilb.UpdateBackendSetRequest,
) (ocilb.UpdateBackendSetResponse, error) {
	f.updateReq = &req
	if f.updateErr != nil {
		return ocilb.UpdateBackendSetResponse{}, f.updateErr
	}
	return ocilb.UpdateBackendSetResponse{OpcWorkRequestId: common.String("wr")}, nil
}

func TestRegisterBackendsComparesMembership(t *testing.T) {
	original := newNLBClient
	t.Cleanup(func() { newNLBClient = original })
	first := ocilb.Backend{IpAddress: common.String("10.0.0.1"), Port: common.Int(30000), Weight: common.Int(1)}
	second := ocilb.Backend{IpAddress: common.String("10.0.0.2"), Port: common.Int(30000), Weight: common.Int(1)}
	otherIP, otherPort, otherWeight, missingWeight, emptyIP := first, first, first, first, first
	otherIP.IpAddress = common.String("10.0.0.3")
	otherPort.Port = common.Int(30001)
	otherWeight.Weight = common.Int(2)
	missingWeight.Weight = nil
	emptyIP.IpAddress = common.String("")
	for _, tc := range []struct {
		name       string
		current    []ocilb.Backend
		desired    []string
		wantUpdate bool
	}{
		{"reordered and duplicated", []ocilb.Backend{second, first, first}, []string{"10.0.0.1", "10.0.0.1", "10.0.0.2"}, false},
		{"empty", nil, nil, false},
		{"changed IP", []ocilb.Backend{otherIP}, []string{"10.0.0.1"}, true},
		{"changed port", []ocilb.Backend{otherPort}, []string{"10.0.0.1"}, true},
		{"changed weight", []ocilb.Backend{otherWeight}, []string{"10.0.0.1"}, true},
		{"changed multiplicity", []ocilb.Backend{first, first, second}, []string{"10.0.0.1", "10.0.0.2", "10.0.0.2"}, true},
		{"incomplete identity", []ocilb.Backend{missingWeight}, []string{"10.0.0.1"}, true},
		{"both IP addresses empty", []ocilb.Backend{emptyIP}, []string{""}, true},
		{"removal", []ocilb.Backend{first}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fullFakeClient{
				getResp: ocilb.GetBackendSetResponse{BackendSet: ocilb.BackendSet{
					HealthChecker: &ocilb.HealthChecker{Protocol: ocilb.HealthCheckProtocolsTcp},
					Policy:        ocilb.NetworkLoadBalancingPolicyFiveTuple,
					Backends:      tc.current,
				}},
				fakeNLBClient: fakeNLBClient{statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusSucceeded}},
			}
			newNLBClient = func(common.ConfigurationProvider) (NetworkLoadBalancerClient, error) { return fake, nil }
			nodes := &corev1.NodeList{}
			for _, ip := range tc.desired {
				node := corev1.Node{}
				if ip != "" {
					node.Status.Addresses = []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: ip}}
				}
				nodes.Items = append(nodes.Items, node)
			}
			spec := api.LBRegistrarSpec{LoadBalancerId: "lb", BackendSetName: "bs", NodePort: 30000, Weight: 1}
			if err := RegisterBackends(context.Background(), nil, spec, nodes); err != nil {
				t.Fatal(err)
			}
			wantWorkRequests := 0
			if tc.wantUpdate {
				wantWorkRequests = 1
			}
			if fake.workRequests != wantWorkRequests {
				t.Errorf("WorkRequest polls = %d, want %d", fake.workRequests, wantWorkRequests)
			}
			if (fake.updateReq != nil) != tc.wantUpdate {
				t.Fatalf("UpdateBackendSet called = %v, want %v", fake.updateReq != nil, tc.wantUpdate)
			}
			if !tc.wantUpdate {
				return
			}
			backends := fake.updateReq.Backends
			if backends == nil || len(backends) != len(tc.desired) {
				t.Fatalf("update backends = %v, want %d backend(s) in a non-nil list", backends, len(tc.desired))
			}
			for i, backend := range backends {
				if *backend.IpAddress != tc.desired[i] || *backend.Port != spec.NodePort || *backend.Weight != spec.Weight {
					t.Errorf("update backend %d = %+v, want %s:%d weight %d", i, backend, tc.desired[i], spec.NodePort, spec.Weight)
				}
			}
		})
	}
}

func TestGetBackendSetAndRegister(t *testing.T) {
	orig := newNLBClient
	origWait := workRequestWait
	defer func() {
		newNLBClient = orig
		workRequestWait = origWait
	}()
	newNLBClient = func(common.ConfigurationProvider) (NetworkLoadBalancerClient, error) {
		return &fullFakeClient{
			getResp: ocilb.GetBackendSetResponse{BackendSet: ocilb.BackendSet{
				Policy:        ocilb.NetworkLoadBalancingPolicyFiveTuple,
				HealthChecker: &ocilb.HealthChecker{Protocol: ocilb.HealthCheckProtocolsTcp},
				Backends: []ocilb.Backend{{
					Name:      common.String("b"),
					IpAddress: common.String("10.0.0.1"),
					Port:      common.Int(80),
					Weight:    common.Int(1),
				}},
			}},
			fakeNLBClient: fakeNLBClient{statuses: []ocilb.OperationStatusEnum{ocilb.OperationStatusSucceeded}},
		}, nil
	}
	workRequestWait = func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time)
		go func() { ch <- time.Time{} }()
		return ch
	}
	spec := api.LBRegistrarSpec{
		LoadBalancerId: "ocid1.networkloadbalancer.oc1..x",
		BackendSetName: "bs",
	}
	targets, err := GetBackendSet(context.Background(), nil, spec)
	if err != nil || len(targets) != 1 {
		t.Fatalf("unexpected targets %v err=%v", targets, err)
	}

	nodes := &corev1.NodeList{
		Items: []corev1.Node{{
			Status: corev1.NodeStatus{
				Addresses: []corev1.NodeAddress{{
					Type:    corev1.NodeInternalIP,
					Address: "10.0.0.2",
				}},
			},
		}},
	}
	updateSpec := api.LBRegistrarSpec{
		LoadBalancerId: "ocid1.networkloadbalancer.oc1..x",
		BackendSetName: "bs",
		NodePort:       30000,
		Weight:         1,
	}
	if err := RegisterBackends(context.Background(), nil, updateSpec, nodes); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type delegatingAPI struct {
	getCalled    bool
	updateCalled bool
	workCalled   bool
}

func (d *delegatingAPI) GetBackendSet(
	ctx context.Context,
	req ocilb.GetBackendSetRequest,
) (ocilb.GetBackendSetResponse, error) {
	d.getCalled = true
	if req.NetworkLoadBalancerId == nil {
		return ocilb.GetBackendSetResponse{}, errors.New("missing id")
	}
	return ocilb.GetBackendSetResponse{}, nil
}

func (d *delegatingAPI) UpdateBackendSet(
	ctx context.Context,
	req ocilb.UpdateBackendSetRequest,
) (ocilb.UpdateBackendSetResponse, error) {
	d.updateCalled = true
	return ocilb.UpdateBackendSetResponse{}, nil
}

func (d *delegatingAPI) GetWorkRequest(
	ctx context.Context,
	req ocilb.GetWorkRequestRequest,
) (ocilb.GetWorkRequestResponse, error) {
	d.workCalled = true
	return ocilb.GetWorkRequestResponse{}, nil
}

func TestOCINLBClientDelegates(t *testing.T) {
	api := &delegatingAPI{}
	client := &ociNLBClient{api: api}

	if _, err := client.GetBackendSet(
		context.Background(),
		ocilb.GetBackendSetRequest{NetworkLoadBalancerId: common.String("id")},
	); err != nil {
		t.Fatalf("GetBackendSet error: %v", err)
	}
	if _, err := client.UpdateBackendSet(context.Background(), ocilb.UpdateBackendSetRequest{}); err != nil {
		t.Fatalf("UpdateBackendSet error: %v", err)
	}
	if _, err := client.GetWorkRequest(context.Background(), ocilb.GetWorkRequestRequest{}); err != nil {
		t.Fatalf("GetWorkRequest error: %v", err)
	}

	if !api.getCalled || !api.updateCalled || !api.workCalled {
		t.Fatalf("expected all methods invoked %+v", api)
	}
}
