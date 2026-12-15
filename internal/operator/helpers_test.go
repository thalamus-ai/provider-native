package operator

import (
	"context"
	"fmt"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	inferencev1 "sigs.k8s.io/gateway-api-inference-extension/api/v1"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	"github.com/thalamus-ai/provider-native/api/v1alpha1"
	"github.com/thalamus-ai/provider-native/internal/operator/testutil"
)

const (
	testNamespace       = "default"
	testGatewayName     = "test-gateway"
	testGatewayListener = "test-listener"
	testRouterSAName    = "thalamus-router"
)

type wantCondition struct {
	typ    v1alpha1.ModelConditionType
	status bool
	reason fmt.Stringer
}

func (c wantCondition) assert(t *testing.T, model *v1alpha1.Model) {
	t.Helper()
	cond := meta.FindStatusCondition(model.Status.Conditions, string(c.typ))
	if cond == nil {
		t.Fatalf("%s condition not found on model", c.typ)
	}

	wantStatus := metav1.ConditionFalse
	if c.status {
		wantStatus = metav1.ConditionTrue
	}

	switch {
	case cond.Status != wantStatus:
		t.Errorf("%s condition status: got %q, want %q", c.typ, cond.Status, wantStatus)
	case cond.Reason != c.reason.String():
		t.Errorf("%s condition reason: got %q, want %q", c.typ, cond.Reason, c.reason)
	case cond.ObservedGeneration != model.Generation:
		t.Errorf("%s condition observedGeneration: got %d, want %d", c.typ, cond.ObservedGeneration, model.Generation)
	}
}

// newTestReconciler returns a ModelReconciler backed by a fake client seeded
// with the given objects and a default artifact for every Model.
func newTestReconciler(t *testing.T, objs ...client.Object) (*ModelReconciler, client.Client) {
	t.Helper()
	s := testutil.NewScheme(t)
	c := fake.NewClientBuilder().WithScheme(s).
		WithObjects(withDefaultArtifacts(objs)...).
		WithStatusSubresource(&v1alpha1.Model{}, &v1alpha1.ModelArtifact{}, &appsv1.Deployment{}, &inferencev1.InferencePool{}, &gatewayv1.HTTPRoute{}).
		Build()

	return &ModelReconciler{
		Client:                   c,
		Scheme:                   s,
		APIReader:                c,
		GatewayName:              testGatewayName,
		ListenerName:             testGatewayListener,
		RouterServiceAccountName: testRouterSAName,
	}, c
}

// newReadyDefaultModel seeds a reconciler with a Model and its ready artifact,
// reconciles, marks all child resources ready, and reconciles again so the
// model reports Ready=True.
func newReadyDefaultModel(t *testing.T) (*v1alpha1.Model, *v1alpha1.ModelArtifact, *ModelReconciler, client.Client) {
	t.Helper()
	model, artifact := testutil.Fixture("tiny-llm", testNamespace).Build()
	r, c := newTestReconciler(t, model, artifact)

	reconcileModelOnce(t, r, "tiny-llm")
	markDeploymentReady(t, c, model.EngineName())
	markDeploymentReady(t, c, model.EPPName())
	markInferencePoolReady(t, c, model.EngineName())
	markHTTPRouteReady(t, c, model.EngineName())
	reconcileModelOnce(t, r, "tiny-llm")

	return model, artifact, r, c
}

// reconcileModelOnce runs a single reconciliation for the named Model and fails
// the test if Reconcile returns an error, model is absent or Synced condition is not met.
func reconcileModelOnce(t *testing.T, r *ModelReconciler, name string) ctrl.Result {
	t.Helper()
	res, err := r.Reconcile(context.Background(), ctrl.Request{
		Name: name, Namespace: testNamespace,
	})
	if err != nil {
		t.Fatalf("Reconcile returned error: %v", err)
	}

	model := new(v1alpha1.Model)
	testutil.MustGet(t, r.Client, name, testNamespace, model)
	wantCondition{v1alpha1.ModelConditionSynced, true, v1alpha1.ModelReasonSynced}.assert(t, model)

	return res
}
