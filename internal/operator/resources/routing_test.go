// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	inferencev1 "sigs.k8s.io/gateway-api-inference-extension/api/v1"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	agentgatewayv1alpha1 "github.com/agentgateway/agentgateway/controller/api/v1alpha1/agentgateway"

	"github.com/thalamus-ai/provider-native/api/v1alpha1"
	"github.com/thalamus-ai/provider-native/internal/operator/testutil"
)

const (
	testGatewayName     = "test-gateway"
	testGatewayListener = "custom-listener"
)

func TestBuildInferencePool(t *testing.T) {
	model := testutil.NewModel("tiny-llm", "default")
	model.Spec.Serving.Router = corev1.PodSpec{
		Containers: []corev1.Container{{Name: "router", Image: "ghcr.io/llm-d/llm-d-router-endpoint-picker:v1.1.0"}},
	}
	pool := BuildInferencePool(model)

	if pool.Name != model.EngineName() {
		t.Errorf("Name:\ngot:  %q\nwant: %q", pool.Name, model.EngineName())
	}
	if len(pool.Spec.TargetPorts) != 1 || pool.Spec.TargetPorts[0].Number != engineHTTPPort {
		t.Error("unexpected TargetPorts")
	}
	if string(pool.Spec.EndpointPickerRef.Name) != model.EPPName() {
		t.Errorf("EndpointPickerRef.Name:\ngot:  %q\nwant: %q", pool.Spec.EndpointPickerRef.Name, model.EPPName())
	}
	if pool.Spec.EndpointPickerRef.Port == nil || pool.Spec.EndpointPickerRef.Port.Number != inferencev1.PortNumber(eppGRPCExtProcPort) {
		t.Errorf("EndpointPickerRef.Port != %d", eppGRPCExtProcPort)
	}
}

func testHTTPRoute(t *testing.T) (*v1alpha1.Model, *gatewayv1.HTTPRoute) {
	t.Helper()
	model := testutil.NewModel("tiny-llm", "default")
	route := BuildHTTPRoute(model, v1alpha1.Identifiers(model.Spec.Aliases, testutil.DefaultModelBaseRepoID), "custom-gateway", testGatewayListener)
	return model, route
}

func TestBuildHTTPRoute(t *testing.T) {
	model, route := testHTTPRoute(t)

	if route.Name != model.EngineName() {
		t.Errorf("route.Name:\ngot:  %q\nwant: %q", route.Name, model.EngineName())
	}
	if route.Namespace != "default" {
		t.Errorf("Namespace:\ngot:  %q\nwant: %q", route.Namespace, "default")
	}
	if len(route.Spec.ParentRefs) != 1 {
		t.Fatalf("len(route.Spec.ParentRefs): %d, want 1", len(route.Spec.ParentRefs))
	}
	parentRef := route.Spec.ParentRefs[0]
	if name := parentRef.Name; name != "custom-gateway" {
		t.Errorf("parentRef.Name:\ngot:  %q\nwant: %q", name, "custom-gateway")
	}
	if section := *parentRef.SectionName; section != testGatewayListener {
		t.Errorf("parentRef.SectionName: got: %q, want %q", section, testGatewayListener)
	}

	rule := route.Spec.Rules[0]
	if len(rule.BackendRefs) != 1 {
		t.Fatalf("len(rule.BackendRefs): %d, want 1", len(rule.BackendRefs))
	}
	backendRef := rule.BackendRefs[0].BackendObjectReference
	if *backendRef.Group != agentgatewayv1alpha1.GroupName || *backendRef.Kind != "AgentgatewayBackend" {
		t.Errorf("backendRef group/kind:\ngot:  %s/%s\nwant: %s/AgentgatewayBackend", *backendRef.Group, *backendRef.Kind, agentgatewayv1alpha1.GroupName)
	}
	if backendRef.Name != gatewayv1.ObjectName(model.Name) {
		t.Errorf("backendRef.Name:\ngot:  %q\nwant: %q", backendRef.Name, model.Name)
	}
}

func TestBuildHTTPRoute_Matches(t *testing.T) {
	_, route := testHTTPRoute(t)

	if got := testutil.HTTPRouteHeaderValues(*route, GatewayBaseModelHeaderName); !slices.Equal(got, []string{"arnir0/Tiny-LLM"}) {
		t.Errorf("served names:\ngot:  %q\nwant: %q", got, []string{"arnir0/Tiny-LLM"})
	}
	rule := route.Spec.Rules[0]
	if len(rule.Matches) != len(modelRoutes) {
		t.Fatalf("len(rule.Matches): %d, want %d", len(rule.Matches), len(modelRoutes))
	}
	for i, want := range modelRoutes {
		match := rule.Matches[i]
		if match.Path == nil || match.Path.Type == nil || *match.Path.Type != gatewayv1.PathMatchExact {
			t.Errorf("matches[%d].path: got %+v, want Exact match", i, match.Path)
			continue
		}
		if *match.Path.Value != want.path {
			t.Errorf("matches[%d].path.value:\ngot:  %q\nwant: %q", i, *match.Path.Value, want.path)
		}
		if len(match.Headers) != 1 || match.Headers[0].Name != GatewayBaseModelHeaderName || match.Headers[0].Value != "arnir0/Tiny-LLM" {
			t.Errorf("matches[%d].headers: got %+v", i, match.Headers)
		}
	}
}

func TestBuildHTTPRoute_Filters(t *testing.T) {
	model, route := testHTTPRoute(t)

	rule := route.Spec.Rules[0]
	if len(rule.Filters) != 1 {
		t.Fatalf("len(rule.Filters): %d, want 1", len(rule.Filters))
	}
	filter := rule.Filters[0]
	if filter.Type != gatewayv1.HTTPRouteFilterRequestHeaderModifier ||
		filter.RequestHeaderModifier == nil ||
		len(filter.RequestHeaderModifier.Set) != 1 {
		t.Fatalf("unexpected route filter: %+v", filter)
	}
	if header := filter.RequestHeaderModifier.Set[0]; header.Name != modelRewriteHeaderName || header.Value != model.Name {
		t.Errorf("model rewrite header:\ngot:  %+v\nwant: %s=%s", header, modelRewriteHeaderName, model.Name)
	}
}

func TestBuildHTTPRoute_Aliases(t *testing.T) {
	model := testutil.NewModel("tiny-llm", "default")
	model.Spec.Aliases = []string{"tiny", "tiny-latest"}
	route := BuildHTTPRoute(model, v1alpha1.Identifiers(model.Spec.Aliases, testutil.DefaultModelBaseRepoID), "custom-gateway", testGatewayListener)

	if route.Name != model.EngineName() {
		t.Errorf("route.Name:\ngot:  %q\nwant: %q", route.Name, model.EngineName())
	}

	rule := route.Spec.Rules[0]
	if len(rule.Matches) != len(model.Spec.Aliases)*len(modelRoutes) {
		t.Fatalf("len(rule.Matches): %d, want %d", len(rule.Matches), len(model.Spec.Aliases)*len(modelRoutes))
	}
	seenNames := make(map[string]bool)
	for _, match := range rule.Matches {
		if len(match.Headers) != 1 || match.Headers[0].Name != GatewayBaseModelHeaderName {
			t.Fatalf("unexpected match headers: %+v", match.Headers)
		}
		if !slices.Contains(model.Spec.Aliases, match.Headers[0].Value) {
			t.Errorf("unexpected served name: %q", match.Headers[0].Value)
		}
		seenNames[match.Headers[0].Value] = true
	}
	for _, alias := range model.Spec.Aliases {
		if !seenNames[alias] {
			t.Errorf("missing matches for alias %q", alias)
		}
	}
}

func testBodyBasedRoutingPolicy() *agentgatewayv1alpha1.AgentgatewayPolicy {
	gateway := &gatewayv1.Gateway{Name: testGatewayName, Namespace: "thalamus"}
	return BuildBodyBasedRoutingPolicy(gateway, testGatewayListener)
}

func assertPolicyTarget(t *testing.T, policy *agentgatewayv1alpha1.AgentgatewayPolicy, name, namespace string, kind gatewayv1.Kind, targetName string) {
	t.Helper()
	if policy.Name != name {
		t.Errorf("policy.Name:\ngot:  %q\nwant: %q", policy.Name, name)
	}
	if policy.Namespace != namespace {
		t.Errorf("policy.Namespace:\ngot:  %q\nwant: %q", policy.Namespace, namespace)
	}
	if len(policy.Spec.TargetRefs) != 1 {
		t.Fatalf("len(policy.Spec.TargetRefs): %d, want 1", len(policy.Spec.TargetRefs))
	}
	ref := policy.Spec.TargetRefs[0]
	if string(ref.Group) != gatewayv1.GroupName || ref.Kind != kind || ref.Name != gatewayv1.ObjectName(targetName) {
		t.Errorf("targetRef:\ngot:  %s/%s %s\nwant: %s/%s %s",
			ref.Group, ref.Kind, ref.Name, gatewayv1.GroupName, kind, targetName)
	}
}

func TestBuildBodyBasedRoutingPolicy(t *testing.T) {
	policy := testBodyBasedRoutingPolicy()
	assertPolicyTarget(t, policy, BodyBasedRoutingPolicyName, "thalamus", "Gateway", testGatewayName)

	ref := policy.Spec.TargetRefs[0]
	if ref.SectionName == nil || *ref.SectionName != testGatewayListener {
		t.Errorf("targetRef.SectionName:\ngot:  %v\nwant: %q", ref.SectionName, testGatewayListener)
	}
}

func TestBuildBodyBasedRoutingPolicy_Transformation(t *testing.T) {
	traffic := testBodyBasedRoutingPolicy().Spec.Traffic

	if traffic == nil || traffic.Phase == nil || *traffic.Phase != agentgatewayv1alpha1.PolicyPhasePreRouting {
		t.Fatalf("traffic.phase:\ngot:  %v\nwant: PreRouting", traffic)
	}
	if traffic.Transformation == nil || traffic.Transformation.Request == nil ||
		len(traffic.Transformation.Request.Set) != 1 {
		t.Fatal("expected one request transformation set entry")
	}
	set := traffic.Transformation.Request.Set[0]
	if set.Name != GatewayBaseModelHeaderName || set.Value != bodyBasedRoutingCELExpression {
		t.Errorf("routing transformation:\ngot:  %+v\nwant: %s=%s", set, GatewayBaseModelHeaderName, bodyBasedRoutingCELExpression)
	}
}
