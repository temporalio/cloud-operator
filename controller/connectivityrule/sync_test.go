package connectivityrule_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	tcloudconnectivityrulev1 "go.temporal.io/cloud-sdk/api/connectivityrule/v1"
	operationv1 "go.temporal.io/cloud-sdk/api/operation/v1"
	tcloudresourcev1 "go.temporal.io/cloud-sdk/api/resource/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"k8s.io/apimachinery/pkg/runtime"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/controller/connectivityrule"
	fakeserver "github.com/temporalio/cloud-operator/pkg/testutil/temporal/cloud/fake/server"
	"github.com/temporalio/cloud-operator/pkg/types"
)

const (
	newRuleID = "rule-new"
	newOpID   = "op-new"
)

// fixtures shared by the ResourceSync tests.
var (
	desired = newRule()

	// notCreated is latest for a rule that doesn't exist in Temporal Cloud
	// yet.
	notCreated = func() *tcloudv1alpha1.ConnectivityRule {
		r := &tcloudv1alpha1.ConnectivityRule{}
		r.ObjectMeta = desired.ObjectMeta
		return r
	}()

	// pendingCreate is latest for a rule the operator created but that
	// GetConnectivityRule hasn't returned yet.
	pendingCreate = func() *tcloudv1alpha1.ConnectivityRule {
		r := notCreated.DeepCopy()
		r.Status.Resource = cloudcommon.ResourceStatus{ID: ruleID, AsyncOperationID: createOpID}
		return r
	}()

	// seenBefore is latest for a rule that GetConnectivityRule returned before
	// but no longer finds.
	seenBefore = func() *tcloudv1alpha1.ConnectivityRule {
		r := notCreated.DeepCopy()
		r.Status.Resource = cloudcommon.ResourceStatus{ID: ruleID}
		return r
	}()
)

// fromCloud returns latest for desired after ResourceLatest found the rule in
// Temporal Cloud in the supplied state.
func fromCloud(
	desired *tcloudv1alpha1.ConnectivityRule,
	state tcloudresourcev1.ResourceState,
) *tcloudv1alpha1.ConnectivityRule {
	return desired.FromProto(cloudRule(state))
}

// runSync checks that ResourceSync doesn't modify desired or latest.
func runSync(
	t *testing.T,
	kubeObjs []runtime.Object,
	desired *tcloudv1alpha1.ConnectivityRule,
	latest *tcloudv1alpha1.ConnectivityRule,
	serverOpts ...fakeserver.NewOption,
) (kttypes.Resource, error) {
	t.Helper()
	r := newReconciler(t, kubeObjs, serverOpts...)
	desiredRes := connectivityrule.NewResource(desired.DeepCopy())
	latestRes := connectivityrule.NewResource(latest.DeepCopy())
	desiredBefore := desiredRes.DeepCopy()
	latestBefore := latestRes.DeepCopy()

	got, err := r.ResourceSync(context.TODO(), desiredRes, latestRes)
	require.Equal(t, desiredBefore.CR(), desiredRes.CR(), "desired must not be mutated")
	require.Equal(t, latestBefore.CR(), latestRes.CR(), "latest must not be mutated")
	require.NotNil(t, got)
	return got, err
}

// recordCreate records the CreateConnectivityRule request so tests can check
// whether it was called. A non-nil err is returned instead of a rule.
func recordCreate(
	err error,
) (*atomic.Pointer[tcloudservicev1.CreateConnectivityRuleRequest], fakeserver.NewOption) {
	var got atomic.Pointer[tcloudservicev1.CreateConnectivityRuleRequest]
	return &got, fakeserver.WithCreateConnectivityRule(func(
		_ context.Context, req *tcloudservicev1.CreateConnectivityRuleRequest,
	) (*tcloudservicev1.CreateConnectivityRuleResponse, error) {
		got.Store(req)
		if err != nil {
			return nil, err
		}
		return &tcloudservicev1.CreateConnectivityRuleResponse{
			ConnectivityRuleId: newRuleID,
			AsyncOperation:     &operationv1.AsyncOperation{Id: newOpID},
		}, nil
	})
}

func TestReconciler_ResourceSync_Create(t *testing.T) {
	withProjectRef := withProject(desired, ref(projectName))
	adopted := desired.DeepCopy()
	adopted.Annotations = map[string]string{
		cloudcommon.AnnotationKeyAdoptedOn: "2026-12-01T00:00:00Z",
	}
	created := cloudcommon.ResourceStatus{ID: newRuleID, AsyncOperationID: newOpID}

	cases := []struct {
		name      string
		desired   *tcloudv1alpha1.ConnectivityRule
		latest    *tcloudv1alpha1.ConnectivityRule
		kubeObjs  []runtime.Object
		createErr error
		opState   operationv1.AsyncOperation_State
		expKind   string
		expErr    string
		// expCreateProject is only checked when expCreate is true.
		expCreate        bool
		expCreateProject string
		expStatus        cloudcommon.ResourceStatus
	}{
		{
			name:      "fail if temporal cloud rejects the create",
			desired:   desired,
			latest:    notCreated,
			createErr: status.Error(codes.InvalidArgument, "bad connection id"),
			expKind:   kindTerminal,
			expErr:    "failed creating tcloud connectivity rule",
			expCreate: true,
		},
		{
			name:      "fail if the earlier create failed",
			desired:   desired,
			latest:    pendingCreate,
			opState:   operationv1.AsyncOperation_STATE_FAILED,
			expKind:   kindTerminal,
			expErr:    `creating tcloud connectivity rule "rule-1" failed`,
			expStatus: pendingCreate.Status.Resource,
		},
		{
			name:      "fail if an adopted rule is gone",
			desired:   adopted,
			latest:    seenBefore,
			expKind:   kindTerminal,
			expErr:    "the operator doesn't recreate an adopted connectivity rule",
			expStatus: adopted.Status.Resource,
		},
		{
			name:      "unready project ref yields a wait without a create",
			desired:   withProjectRef,
			latest:    notCreated,
			kubeObjs:  []runtime.Object{referencedProject(cloudcommon.ResourceStateActivating)},
			expKind:   kindRequeue,
			expErr:    "spec.project (apps/orders)",
			expStatus: notCreated.Status.Resource,
		},
		{
			name:      "rule without a project yields a create in the default project",
			desired:   desired,
			latest:    notCreated,
			expKind:   kindRequeue,
			expErr:    `created tcloud connectivity rule "rule-new"`,
			expCreate: true,
			expStatus: created,
		},
		{
			name:             "project ref yields a create in its project",
			desired:          withProjectRef,
			latest:           notCreated,
			kubeObjs:         []runtime.Object{referencedProject(cloudcommon.ResourceStateActive)},
			expKind:          kindRequeue,
			expCreate:        true,
			expCreateProject: projectID,
			expStatus:        created,
		},
		{
			name:             "project id yields a create in that project",
			desired:          withProject(desired, id("p-other")),
			latest:           notCreated,
			expKind:          kindRequeue,
			expCreate:        true,
			expCreateProject: "p-other",
			expStatus:        created,
		},
		{
			name:      "running create yields a wait without a second create",
			desired:   desired,
			latest:    pendingCreate,
			opState:   operationv1.AsyncOperation_STATE_IN_PROGRESS,
			expKind:   kindRequeue,
			expErr:    `waiting for tcloud connectivity rule "rule-1" to be created`,
			expStatus: pendingCreate.Status.Resource,
		},
		{
			name:      "finished create of a missing rule yields a new create",
			desired:   desired,
			latest:    pendingCreate,
			opState:   operationv1.AsyncOperation_STATE_FULFILLED,
			expKind:   kindRequeue,
			expCreate: true,
			expStatus: created,
		},
		{
			name:      "missing rule seen before yields a new create",
			desired:   desired,
			latest:    seenBefore,
			expKind:   kindRequeue,
			expCreate: true,
			expStatus: created,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			req, onCreate := recordCreate(tc.createErr)
			serverOpts := []fakeserver.NewOption{onCreate}
			if tc.opState != operationv1.AsyncOperation_STATE_UNSPECIFIED {
				serverOpts = append(serverOpts, asyncOperation(createOpID, tc.opState))
			}

			got, err := runSync(tt, tc.kubeObjs, tc.desired, tc.latest, serverOpts...)

			requireErrKind(tt, tc.expKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			if tc.expCreate {
				gotReq := req.Load()
				require.NotNil(gotReq)
				require.True(proto.Equal(desired.Spec.ToProto(), gotReq.GetSpec()), "%v", gotReq.GetSpec())
				require.Equal(tc.expCreateProject, gotReq.GetProjectId())
			} else {
				require.Nil(req.Load())
			}
			require.Equal(tc.expStatus, statusOf(got))
		})
	}
}

func TestReconciler_ResourceSync_Existing(t *testing.T) {
	active := tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVE

	otherConnection := desired.DeepCopy()
	otherConnection.Spec.Private.ConnectionID = "vpce-0fedcba9876543210"

	publicRule := desired.DeepCopy()
	publicRule.Spec.Private = nil
	publicRule.Spec.Public = &tcloudv1alpha1.PublicConnectivityRule{}

	withProjectRef := withProject(desired, ref(projectName))
	inOtherProject := fromCloud(withProjectRef, active)
	inOtherProject.Status.References.Project = "p-other"

	// No Temporal Cloud handlers are set, so any call fails the case.
	cases := []struct {
		name     string
		desired  *tcloudv1alpha1.ConnectivityRule
		latest   *tcloudv1alpha1.ConnectivityRule
		kubeObjs []runtime.Object
		expKind  string
		expErr   string
	}{
		{
			name:    "fail if temporal cloud has another connection id",
			desired: otherConnection,
			latest:  fromCloud(otherConnection, active),
			expKind: kindTerminal,
			expErr: `tcloud connectivity rule "rule-1": Temporal Cloud reports a private rule in region "aws-us-west-2" ` +
				`with connectionID "vpce-0123456789abcdef0" but the spec is a private rule in region ` +
				`"aws-us-west-2" with connectionID "vpce-0fedcba9876543210"`,
		},
		{
			name:    "fail if temporal cloud has a private rule for a public spec",
			desired: publicRule,
			latest:  fromCloud(publicRule, active),
			expKind: kindTerminal,
			expErr:  "but the spec is a public rule with enableStableIPs false",
		},
		{
			name:     "fail if the rule is in another project than spec.project",
			desired:  withProjectRef,
			latest:   inOtherProject,
			kubeObjs: []runtime.Object{referencedProject(cloudcommon.ResourceStateActive)},
			expKind:  kindTerminal,
			expErr:   `Temporal Cloud reports project "p-other" but spec.project is "p-orders"`,
		},
		{
			name:    "fail if the rule failed to activate",
			desired: desired,
			latest:  fromCloud(desired, tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVATION_FAILED),
			expKind: kindTerminal,
			expErr:  "contact Temporal Cloud support",
		},
		{
			name:    "activating rule yields a wait",
			desired: desired,
			latest:  fromCloud(desired, tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVATING),
			expKind: kindRequeue,
		},
		{
			name:    "matching active rule yields no error",
			desired: desired,
			latest:  fromCloud(desired, active),
		},
		{
			name:     "matching project ref yields no error",
			desired:  withProjectRef,
			latest:   fromCloud(withProjectRef, active),
			kubeObjs: []runtime.Object{referencedProject(cloudcommon.ResourceStateActive)},
		},
		{
			name:     "unready project ref yields no project check",
			desired:  withProjectRef,
			latest:   inOtherProject,
			kubeObjs: []runtime.Object{referencedProject(cloudcommon.ResourceStateActivating)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)

			got, err := runSync(tt, tc.kubeObjs, tc.desired, tc.latest)

			requireErrKind(tt, tc.expKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			require.Equal(tc.latest.Status.Resource, statusOf(got))
		})
	}
}

func TestReconciler_ResourceSync_Adopt(t *testing.T) {
	active := tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVE

	// found returns latest for an adopt CR whose rule ResourceLatest found in
	// Temporal Cloud.
	found := func(
		desired *tcloudv1alpha1.ConnectivityRule,
		rule *tcloudconnectivityrulev1.ConnectivityRule,
	) *tcloudv1alpha1.ConnectivityRule {
		return desired.FromProto(rule)
	}

	withSpec := newAdoptRule()
	withSpec.Spec = newRule().Spec

	otherSpec := withSpec.DeepCopy()
	otherSpec.Spec.Private.Region = "aws-us-east-1"

	withProjectRef := withProject(newAdoptRule(), ref(projectName))
	withOtherProject := withProject(newAdoptRule(), id("p-other"))

	deleting := cloudRule(tcloudresourcev1.ResourceState_RESOURCE_STATE_DELETING)

	cases := []struct {
		name       string
		desired    *tcloudv1alpha1.ConnectivityRule
		latest     *tcloudv1alpha1.ConnectivityRule
		kubeObjs   []runtime.Object
		expKind    string
		expErr     string
		expAdopted bool
	}{
		{
			name:    "fail if the found rule has another spec",
			desired: otherSpec,
			latest:  found(otherSpec, cloudRule(active)),
			expKind: kindTerminal,
			expErr:  `can't adopt tcloud connectivity rule "rule-1": Temporal Cloud reports a private rule in region "aws-us-west-2"`,
		},
		{
			name:    "fail if the found rule is in another project",
			desired: withOtherProject,
			latest:  found(withOtherProject, cloudRule(active)),
			expKind: kindTerminal,
			expErr:  `Temporal Cloud reports project "p-orders" but spec.project is "p-other"`,
		},
		{
			name:    "fail if the found rule is being deleted",
			desired: newAdoptRule(),
			latest:  found(newAdoptRule(), deleting),
			expKind: kindTerminal,
			expErr:  `can't adopt tcloud connectivity rule "rule-1" in state "Deleting"`,
		},
		{
			name:     "unready project ref yields a wait",
			desired:  withProjectRef,
			latest:   found(withProjectRef, cloudRule(active)),
			kubeObjs: []runtime.Object{referencedProject(cloudcommon.ResourceStateActivating)},
			expKind:  kindRequeue,
			expErr:   "spec.project (apps/orders)",
		},
		{
			name:       "CR without a spec yields the found rule adopted",
			desired:    newAdoptRule(),
			latest:     found(newAdoptRule(), cloudRule(active)),
			expAdopted: true,
		},
		{
			name:       "matching spec yields the found rule adopted",
			desired:    withSpec,
			latest:     found(withSpec, cloudRule(active)),
			expAdopted: true,
		},
		{
			name:       "matching project ref yields the found rule adopted",
			desired:    withProjectRef,
			latest:     found(withProjectRef, cloudRule(active)),
			kubeObjs:   []runtime.Object{referencedProject(cloudcommon.ResourceStateActive)},
			expAdopted: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)

			before := time.Now().Truncate(time.Second)
			got, err := runSync(tt, tc.kubeObjs, tc.desired, tc.latest)

			requireErrKind(tt, tc.expKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			gotRes := got.(types.Resource)
			adoptedOn, err := gotRes.AdoptedOn()
			require.NoError(err)
			if !tc.expAdopted {
				// A failed adoption doesn't link the CR to the found rule.
				require.Nil(adoptedOn)
				require.Empty(statusOf(got).ID)
				return
			}
			require.NotNil(adoptedOn)
			require.False(adoptedOn.Before(before), "adopted-on %s is before %s", adoptedOn, before)
			require.Equal(ruleID, statusOf(got).ID)
			// Temporal Cloud's spec is copied into the CR.
			require.Equal(tc.latest.Spec, ruleOf(got).Spec)
		})
	}
}
