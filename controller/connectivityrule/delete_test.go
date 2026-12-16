package connectivityrule_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	operationv1 "go.temporal.io/cloud-sdk/api/operation/v1"
	tcloudresourcev1 "go.temporal.io/cloud-sdk/api/resource/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/controller/connectivityrule"
	fakeserver "github.com/temporalio/cloud-operator/pkg/testutil/temporal/cloud/fake/server"
)

// recordDelete records the DeleteConnectivityRule request. A non-nil err is
// returned instead of an async operation.
func recordDelete(
	err error,
) (*atomic.Pointer[tcloudservicev1.DeleteConnectivityRuleRequest], fakeserver.NewOption) {
	var got atomic.Pointer[tcloudservicev1.DeleteConnectivityRuleRequest]
	return &got, fakeserver.WithDeleteConnectivityRule(func(
		_ context.Context, req *tcloudservicev1.DeleteConnectivityRuleRequest,
	) (*tcloudservicev1.DeleteConnectivityRuleResponse, error) {
		got.Store(req)
		if err != nil {
			return nil, err
		}
		return &tcloudservicev1.DeleteConnectivityRuleResponse{
			AsyncOperation: &operationv1.AsyncOperation{Id: deleteOpID},
		}, nil
	})
}

// runDelete checks that ResourceDelete leaves its argument unchanged.
func runDelete(
	t *testing.T,
	cr *tcloudv1alpha1.ConnectivityRule,
	serverOpts ...fakeserver.NewOption,
) (kttypes.Resource, error) {
	t.Helper()
	r := newReconciler(t, nil, serverOpts...)
	original := connectivityrule.NewResource(cr.DeepCopy())
	before := original.DeepCopy()

	got, err := r.ResourceDelete(context.TODO(), original)
	require.Equal(t, before.CR(), original.CR(), "original must not be mutated")
	require.NotNil(t, got)
	return got, err
}

func TestReconciler_ResourceDelete(t *testing.T) {
	retain := linkedRule(cloudcommon.ResourceStateActive, "")
	retain.Annotations = map[string]string{
		cloudcommon.AnnotationKeyDeletionPolicy: string(cloudcommon.DeletionPolicyRetain),
	}
	active := linkedRule(cloudcommon.ResourceStateActive, "")
	deleting := linkedRule(cloudcommon.ResourceStateDeleting, deleteOpID)
	deleteFailed := linkedRule(cloudcommon.ResourceStateDeleteFailed, deleteOpID)
	// creating is a rule the operator created but that GetConnectivityRule
	// hasn't returned yet.
	creating := linkedRule("", createOpID)

	activating := linkedRule(cloudcommon.ResourceStateActivating, "")

	cases := []struct {
		name    string
		cr      *tcloudv1alpha1.ConnectivityRule
		opState operationv1.AsyncOperation_State
		// When getState and getErr are both zero, GetConnectivityRule is
		// unset, so calling it fails the case.
		getState    tcloudresourcev1.ResourceState
		getErr      error
		deleteErr   error
		expErrKind  string
		expErr      string
		expDeleted  bool
		expResource cloudcommon.ResourceStatus
	}{
		{
			name:        "fail if an earlier delete failed",
			cr:          deleteFailed,
			expErrKind:  kindTerminal,
			expErr:      "previously failed",
			expResource: deleteFailed.Status.Resource,
		},
		{
			name:        "fail if the rule can't be read",
			cr:          active,
			getErr:      status.Error(codes.PermissionDenied, "denied"),
			expErrKind:  kindOther,
			expErr:      "failed getting tcloud connectivity rule rule-1",
			expResource: active.Status.Resource,
		},
		{
			name:        "fail if temporal cloud rejects the delete",
			cr:          active,
			getState:    tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVE,
			deleteErr:   status.Error(codes.FailedPrecondition, "rule is in use"),
			expErrKind:  kindOther,
			expErr:      "failed deleting tcloud connectivity rule rule-1",
			expDeleted:  true,
			expResource: active.Status.Resource,
		},
		{
			name:        "never created rule yields done",
			cr:          newRule(),
			expResource: newRule().Status.Resource,
		},
		{
			name:        "retain policy yields the rule kept",
			cr:          retain,
			expResource: retain.Status.Resource,
		},
		{
			name:        "running earlier delete yields a wait",
			cr:          deleting,
			opState:     operationv1.AsyncOperation_STATE_IN_PROGRESS,
			expErrKind:  kindRequeue,
			expResource: deleting.Status.Resource,
		},
		{
			// Deleting the CR before the create finishes would orphan the
			// rule in Temporal Cloud.
			name:        "running create yields a wait before deleting",
			cr:          creating,
			opState:     operationv1.AsyncOperation_STATE_IN_PROGRESS,
			expErrKind:  kindRequeue,
			expErr:      `waiting for tcloud connectivity rule "rule-1" to be created`,
			expResource: creating.Status.Resource,
		},
		{
			name:        "failed create yields done",
			cr:          creating,
			opState:     operationv1.AsyncOperation_STATE_FAILED,
			expResource: creating.Status.Resource,
		},
		{
			name:        "rule temporal cloud no longer has yields done",
			cr:          active,
			getErr:      status.Error(codes.NotFound, "connectivity rule not found"),
			expResource: active.Status.Resource,
		},
		{
			name:        "activating rule yields a wait before deleting",
			cr:          activating,
			getState:    tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVATING,
			expErrKind:  kindRequeue,
			expErr:      "waiting for tcloud connectivity rule rule-1 to finish",
			expResource: activating.Status.Resource,
		},
		{
			name:        "active rule yields a delete with the current resource version",
			cr:          active,
			getState:    tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVE,
			expErrKind:  kindRequeue,
			expErr:      "deleting tcloud connectivity rule rule-1 (async operation op-delete)",
			expDeleted:  true,
			expResource: linkedRule(cloudcommon.ResourceStateDeleting, deleteOpID).Status.Resource,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			deleted, onDelete := recordDelete(tc.deleteErr)
			serverOpts := []fakeserver.NewOption{onDelete}
			if tc.opState != operationv1.AsyncOperation_STATE_UNSPECIFIED {
				serverOpts = append(serverOpts, asyncOperation(tc.cr.Status.Resource.AsyncOperationID, tc.opState))
			}
			switch {
			case tc.getErr != nil:
				serverOpts = append(serverOpts, fakeserver.OnGetConnectivityRuleReturn(nil, tc.getErr))
			case tc.getState != tcloudresourcev1.ResourceState_RESOURCE_STATE_UNSPECIFIED:
				serverOpts = append(serverOpts, getRule(cloudRule(tc.getState)))
			}

			got, err := runDelete(tt, tc.cr, serverOpts...)

			requireErrKind(tt, tc.expErrKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			if tc.expDeleted {
				req := deleted.Load()
				require.NotNil(req)
				require.Equal(ruleID, req.GetConnectivityRuleId())
				require.Equal("rv-2", req.GetResourceVersion())
			} else {
				require.Nil(deleted.Load())
			}
			require.Equal(tc.expResource, statusOf(got))
		})
	}
}
