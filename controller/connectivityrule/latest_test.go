package connectivityrule_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	tcloudresourcev1 "go.temporal.io/cloud-sdk/api/resource/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/controller/connectivityrule"
	fakeserver "github.com/temporalio/cloud-operator/pkg/testutil/temporal/cloud/fake/server"
)

func TestReconciler_ResourceLatest(t *testing.T) {
	active := cloudRule(tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVE)
	notFound := fakeserver.OnGetConnectivityRuleReturn(nil, status.Error(codes.NotFound, "gone"))
	denied := fakeserver.OnGetConnectivityRuleReturn(nil, status.Error(codes.PermissionDenied, "denied"))

	// pendingCreate is a rule the operator created but that
	// GetConnectivityRule hasn't returned yet.
	pendingCreate := linkedRule("", createOpID)
	pendingCreate.Status.Resource.Version = ""

	// When serverOpts is empty, GetConnectivityRule is unset, so calling it
	// fails the case.
	cases := []struct {
		name       string
		cr         *tcloudv1alpha1.ConnectivityRule
		serverOpts []fakeserver.NewOption
		expErr     string
		expSpec    tcloudv1alpha1.ConnectivityRuleSpec
		expStatus  cloudcommon.ResourceStatus
		expProject string
	}{
		{
			name:       "fail if the rule to adopt doesn't exist",
			cr:         newAdoptRule(),
			serverOpts: []fakeserver.NewOption{notFound},
			expErr:     `no tcloud connectivity rule with ID "rule-1" to adopt`,
		},
		{
			name:       "fail if the rule to adopt can't be read",
			cr:         newAdoptRule(),
			serverOpts: []fakeserver.NewOption{denied},
			expErr:     `failed getting tcloud connectivity rule "rule-1" to adopt`,
		},
		{
			name:       "fail if the linked rule can't be read",
			cr:         linkedRule(cloudcommon.ResourceStateActive, ""),
			serverOpts: []fakeserver.NewOption{denied},
			expErr:     "failed getting tcloud connectivity rule",
		},
		{
			name: "never created rule yields an empty spec and status",
			cr:   newRule(),
		},
		{
			name:       "linked rule yields its spec and status from temporal cloud",
			cr:         linkedRule(cloudcommon.ResourceStateActive, ""),
			serverOpts: []fakeserver.NewOption{getRule(active)},
			expSpec:    newRule().Spec,
			expStatus: cloudcommon.ResourceStatus{
				ID: ruleID, Version: "rv-2", State: cloudcommon.ResourceStateActive,
			},
			expProject: projectID,
		},
		{
			name:       "adopt CR yields the rule from temporal cloud",
			cr:         newAdoptRule(),
			serverOpts: []fakeserver.NewOption{getRule(active)},
			expSpec:    newRule().Spec,
			expStatus: cloudcommon.ResourceStatus{
				ID: ruleID, Version: "rv-2", State: cloudcommon.ResourceStateActive,
			},
			expProject: projectID,
		},
		{
			name:       "not found right after the create yields the id and operation",
			cr:         pendingCreate,
			serverOpts: []fakeserver.NewOption{notFound},
			expStatus:  cloudcommon.ResourceStatus{ID: ruleID, AsyncOperationID: createOpID},
		},
		{
			name:       "not found after it was seen yields the id without its last operation",
			cr:         linkedRule(cloudcommon.ResourceStateActive, "op-old"),
			serverOpts: []fakeserver.NewOption{notFound},
			expStatus:  cloudcommon.ResourceStatus{ID: ruleID},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			r := newReconciler(tt, nil, tc.serverOpts...)
			current := connectivityrule.NewResource(tc.cr.DeepCopy())
			before := current.DeepCopy()

			got, err := r.ResourceLatest(context.TODO(), current)
			require.Equal(before.CR(), current.CR(), "current must not be mutated")
			require.NotNil(got)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
				return
			}
			require.NoError(err)
			gotRule := ruleOf(got)
			require.Equal(tc.expSpec, gotRule.Spec)
			require.Equal(tc.expStatus, gotRule.Status.Resource)
			require.Equal(tc.expProject, gotRule.Status.References.Project)
			// Object metadata is kept from the CR.
			require.Equal(ruleName, gotRule.Name)
			require.Equal(kubeNamespace, gotRule.Namespace)
		})
	}
}
