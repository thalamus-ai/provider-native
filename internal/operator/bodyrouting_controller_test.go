// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package operator

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	agentgatewayv1alpha1 "github.com/agentgateway/agentgateway/controller/api/v1alpha1/agentgateway"

	"github.com/thalamus-ai/provider-native/internal/operator/resources"
	"github.com/thalamus-ai/provider-native/internal/operator/testutil"
)

func reconcileBodyRoutingOnce(t *testing.T, r *BodyRoutingReconciler) {
	t.Helper()
	_, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: testGatewayName, Namespace: testNamespace,
	})
	if err != nil {
		t.Fatalf("Reconcile returned error: %v", err)
	}
}

func mustGetBodyRoutingPolicy(t *testing.T, r *BodyRoutingReconciler) *agentgatewayv1alpha1.AgentgatewayPolicy {
	t.Helper()
	return testutil.MustGet(t, r.Client, resources.BodyBasedRoutingPolicyName, testNamespace, &agentgatewayv1alpha1.AgentgatewayPolicy{})
}

func TestBodyRoutingReconcile_NoGateway(t *testing.T) {
	s := testutil.NewScheme(t)
	c := fake.NewClientBuilder().WithScheme(s).Build()
	r := &BodyRoutingReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileBodyRoutingOnce(t, r)

	testutil.MustNotGet(t, c, resources.BodyBasedRoutingPolicyName, testNamespace, &agentgatewayv1alpha1.AgentgatewayPolicy{})
}

func TestBodyRoutingReconcile_DeletingGateway(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	now := metav1.Now()
	gateway.DeletionTimestamp = &now
	gateway.Finalizers = []string{"example.com/test"}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway).Build()
	r := &BodyRoutingReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileBodyRoutingOnce(t, r)

	testutil.MustNotGet(t, c, resources.BodyBasedRoutingPolicyName, testNamespace, &agentgatewayv1alpha1.AgentgatewayPolicy{})
}

func TestBodyRoutingReconcile_CreatesPolicy(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway).Build()
	r := &BodyRoutingReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileBodyRoutingOnce(t, r)

	policy := mustGetBodyRoutingPolicy(t, r)
	mustAssertOwnedByGateway(t, policy, gateway)
}

func TestBodyRoutingReconcile_UpdatesModelRewriteValue(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	policy := resources.BuildBodyBasedRoutingPolicy(gateway, testGatewayListener)
	policy.Spec.Traffic.Transformation.Request.Set[1].Value = "model"
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway, policy).Build()
	r := &BodyRoutingReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileBodyRoutingOnce(t, r)

	fixed := mustGetBodyRoutingPolicy(t, r)
	set := fixed.Spec.Traffic.Transformation.Request.Set
	if set[1].Name != "x-llm-d-model-name-rewrite" || set[1].Value != "'/models/base'" {
		t.Errorf("model rewrite transformation:\ngot:  %+v\nwant: x-llm-d-model-name-rewrite='/models/base'", set[1])
	}
}

func TestBodyRoutingReconcile_ReappliesModifiedPolicy(t *testing.T) {
	s := testutil.NewScheme(t)
	gateway := newGateway()
	policy := resources.BuildBodyBasedRoutingPolicy(gateway, testGatewayListener)
	policy.Spec.Traffic.Transformation = nil
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(gateway, policy).Build()
	r := &BodyRoutingReconciler{Client: c, Scheme: s, GatewayName: testGatewayName, ListenerName: testGatewayListener}

	reconcileBodyRoutingOnce(t, r)

	fixed := mustGetBodyRoutingPolicy(t, r)
	if fixed.Spec.Traffic.Transformation == nil ||
		fixed.Spec.Traffic.Transformation.Request == nil ||
		len(fixed.Spec.Traffic.Transformation.Request.Set) != 2 {
		t.Fatalf("transformation not restored:\ngot:  %+v", fixed.Spec.Traffic.Transformation)
	}
	set := fixed.Spec.Traffic.Transformation.Request.Set
	if set[0].Name != "X-Gateway-Base-Model-Name" {
		t.Errorf("transformation header name:\ngot:  %q\nwant: %q", set[0].Name, "X-Gateway-Base-Model-Name")
	}
	if set[1].Name != "x-llm-d-model-name-rewrite" || set[1].Value != "'/models/base'" {
		t.Errorf("model rewrite transformation:\ngot:  %+v\nwant: x-llm-d-model-name-rewrite='/models/base'", set[1])
	}
}
