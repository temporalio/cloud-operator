package connectivityrule_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	ctrlerrors "github.com/temporalio/kube-temporal/pkg/controller/errors"
	"github.com/temporalio/kube-temporal/pkg/controller/requeue"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	tcloudconnectivityrulev1 "go.temporal.io/cloud-sdk/api/connectivityrule/v1"
	operationv1 "go.temporal.io/cloud-sdk/api/operation/v1"
	tcloudresourcev1 "go.temporal.io/cloud-sdk/api/resource/v1"
	"k8s.io/apimachinery/pkg/runtime"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/controller/connectivityrule"
	"github.com/temporalio/cloud-operator/pkg/reconciler/base"
	"github.com/temporalio/cloud-operator/pkg/testutil/kube"
	fakeserver "github.com/temporalio/cloud-operator/pkg/testutil/temporal/cloud/fake/server"
)

const (
	kubeNamespace = "apps"
	ruleName      = "payments-vpce"
	ruleID        = "rule-1"
	projectName   = "orders"
	projectID     = "p-orders"
	createOpID    = "op-create"
	deleteOpID    = "op-delete"
	region        = "aws-us-west-2"
	vpceID        = "vpce-0123456789abcdef0"
)

// newReconciler returns a Reconciler that talks to a fake Temporal Cloud server
// set up with serverOpts, and reads CRs from a fake Kubernetes client holding
// kubeObjs.
func newReconciler(
	t *testing.T,
	kubeObjs []runtime.Object,
	serverOpts ...fakeserver.NewOption,
) *connectivityrule.Reconciler {
	t.Helper()
	srv, err := fakeserver.New(serverOpts...)
	require.NoError(t, err)
	t.Cleanup(srv.Start())
	tcc, err := srv.Client()
	require.NoError(t, err)

	// Set the Kubernetes client directly to keep the fake Cloud client as the default.
	kc := kube.NewFakeClient(kubeObjs...)
	r := connectivityrule.NewReconciler(base.WithDefaultCloudClient(*tcc))
	r.SetKubeClient(kc)
	r.SetKubeReader(kc)
	return r
}

// referencedProject returns the orders Project CR that rules in these tests
// can reference, with the supplied state and projectID.
func referencedProject(state cloudcommon.ResourceState) *tcloudv1alpha1.Project {
	p := &tcloudv1alpha1.Project{}
	p.Namespace = kubeNamespace
	p.Name = projectName
	p.Status.Resource.ID = projectID
	p.Status.Resource.State = state
	return p
}

// newRule returns the payments-vpce ConnectivityRule CR, a private AWS rule
// without a project.
func newRule() *tcloudv1alpha1.ConnectivityRule {
	r := &tcloudv1alpha1.ConnectivityRule{}
	r.Namespace = kubeNamespace
	r.Name = ruleName
	r.Spec.Private = &tcloudv1alpha1.PrivateConnectivityRule{
		Region:       region,
		ConnectionID: vpceID,
	}
	return r
}

// withProject returns a copy of cr whose spec.project is refOrID.
func withProject(
	cr *tcloudv1alpha1.ConnectivityRule,
	refOrID cloudcommon.ResourceReferenceOrID,
) *tcloudv1alpha1.ConnectivityRule {
	out := cr.DeepCopy()
	out.Spec.Project = &refOrID
	return out
}

// newAdoptRule returns a ConnectivityRule CR that adopts the Temporal Cloud
// rule ruleID, with spec left out.
func newAdoptRule() *tcloudv1alpha1.ConnectivityRule {
	r := &tcloudv1alpha1.ConnectivityRule{}
	r.Namespace = kubeNamespace
	r.Name = ruleName
	r.Annotations = map[string]string{
		cloudcommon.AnnotationKeyAdoptionPolicy: string(cloudcommon.AdoptionPolicyAdopt),
		cloudcommon.AnnotationKeyResourceID:     ruleID,
	}
	return r
}

// linkedRule returns the payments-vpce ConnectivityRule CR linked to ruleID,
// with the supplied state and async operation in its status.
func linkedRule(state cloudcommon.ResourceState, opID string) *tcloudv1alpha1.ConnectivityRule {
	r := newRule()
	r.Status.Resource = cloudcommon.ResourceStatus{
		ID: ruleID, Version: "rv-1", State: state, AsyncOperationID: opID,
	}
	return r
}

// cloudRule returns the Temporal Cloud rule matching newRule, in projectID,
// in the supplied state and at resource version rv-2.
func cloudRule(state tcloudresourcev1.ResourceState) *tcloudconnectivityrulev1.ConnectivityRule {
	return &tcloudconnectivityrulev1.ConnectivityRule{
		Id:              ruleID,
		Spec:            newRule().Spec.ToProto(),
		ResourceVersion: "rv-2",
		State:           state,
		ProjectId:       projectID,
	}
}

// getRule makes GetConnectivityRule return rule.
func getRule(rule *tcloudconnectivityrulev1.ConnectivityRule) fakeserver.NewOption {
	return fakeserver.OnGetConnectivityRuleReturn(
		&tcloudservicev1.GetConnectivityRuleResponse{ConnectivityRule: rule}, nil,
	)
}

// asyncOperation makes GetAsyncOperation return the operation with the
// supplied ID and state.
func asyncOperation(opID string, state operationv1.AsyncOperation_State) fakeserver.NewOption {
	return fakeserver.OnGetAsyncOperationReturn(&tcloudservicev1.GetAsyncOperationResponse{
		AsyncOperation: &operationv1.AsyncOperation{
			Id: opID, State: state, FailureReason: "nope",
		},
	}, nil)
}

func ref(name string) cloudcommon.ResourceReferenceOrID {
	return cloudcommon.ResourceReferenceOrID{Ref: &cloudcommon.ResourceReference{Name: name}}
}

func id(s string) cloudcommon.ResourceReferenceOrID {
	return cloudcommon.ResourceReferenceOrID{ID: s}
}

func ruleOf(res kttypes.Resource) *tcloudv1alpha1.ConnectivityRule {
	return res.CR().(*tcloudv1alpha1.ConnectivityRule)
}

func statusOf(res kttypes.Resource) cloudcommon.ResourceStatus {
	return ruleOf(res).Status.Resource
}

// Kinds of error the kube-temporal controller handles differently.
const (
	kindRequeue  = "requeue"
	kindTerminal = "terminal"
	kindOther    = "other"
)

// requireErrKind checks that err is of the supplied kind, or nil when kind is
// empty.
func requireErrKind(t *testing.T, kind string, err error) {
	t.Helper()
	var requeueAfter *requeue.RequeueNeededAfter
	var terminal *ctrlerrors.TerminalError
	switch kind {
	case "":
		require.NoError(t, err)
	case kindRequeue:
		require.ErrorAs(t, err, &requeueAfter)
	case kindTerminal:
		require.ErrorAs(t, err, &terminal)
	case kindOther:
		require.Error(t, err)
		require.False(t, errors.As(err, &requeueAfter), "err: %v", err)
		require.False(t, errors.As(err, &terminal), "err: %v", err)
	default:
		t.Fatalf("unknown error kind %q", kind)
	}
}
