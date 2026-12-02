package usergroup_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	tcloudidentityv1 "go.temporal.io/cloud-sdk/api/identity/v1"
	operationv1 "go.temporal.io/cloud-sdk/api/operation/v1"
	"google.golang.org/protobuf/proto"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/controller/usergroup"
	fakeserver "github.com/temporalio/cloud-operator/pkg/testutil/temporal/cloud/fake/server"
	"github.com/temporalio/cloud-operator/pkg/types"
)

const (
	createOpID = "op-create"
	newGroupID = "group-new"
	newOpID    = "op-new"
)

// fixtures shared by the ResourceSync tests.
var (
	desired = newUserGroup()

	// notCreated is latest for a user group that doesn't exist in Temporal
	// Cloud yet, with its reference resolved.
	notCreated = func() *tcloudv1alpha1.UserGroup {
		g := &tcloudv1alpha1.UserGroup{}
		g.ObjectMeta = desired.ObjectMeta
		g.Status.References = resolvedRefs(nsID)
		return g
	}()

	// pendingCreate is latest for a user group the operator created but that
	// GetUserGroup hasn't returned yet.
	pendingCreate = func() *tcloudv1alpha1.UserGroup {
		g := notCreated.DeepCopy()
		g.Status.Resource = cloudcommon.ResourceStatus{ID: groupID, AsyncOperationID: createOpID}
		return g
	}()

	// seenBefore is latest for a user group that GetUserGroup returned before
	// but no longer finds.
	seenBefore = func() *tcloudv1alpha1.UserGroup {
		g := notCreated.DeepCopy()
		g.Status.Resource = cloudcommon.ResourceStatus{ID: groupID}
		return g
	}()

	// active is latest for a user group that matches desired.
	active = func() *tcloudv1alpha1.UserGroup {
		g := desired.DeepCopy()
		g.Spec = tcloudv1alpha1.UserGroupSpec{}.FromProto(cloudSpec())
		g.Status.Resource = cloudcommon.ResourceStatus{
			ID: groupID, Version: "rv-1", State: cloudcommon.ResourceStateActive,
		}
		g.Status.References = resolvedRefs(nsID)
		return g
	}()
)

// runSync checks that ResourceSync doesn't modify desired or latest.
func runSync(
	t *testing.T,
	desired *tcloudv1alpha1.UserGroup,
	latest *tcloudv1alpha1.UserGroup,
	serverOpts ...fakeserver.NewOption,
) (kttypes.Resource, error) {
	t.Helper()
	r := newReconciler(t, nil, serverOpts...)
	desiredRes := usergroup.NewResource(desired.DeepCopy())
	latestRes := usergroup.NewResource(latest.DeepCopy())
	desiredBefore := desiredRes.DeepCopy()
	latestBefore := latestRes.DeepCopy()

	got, err := r.ResourceSync(context.TODO(), desiredRes, latestRes)
	require.Equal(t, desiredBefore.CR(), desiredRes.CR(), "desired must not be mutated")
	require.Equal(t, latestBefore.CR(), latestRes.CR(), "latest must not be mutated")
	require.NotNil(t, got)
	return got, err
}

// recordCreate records the CreateUserGroup request so tests can check whether
// it was called.
func recordCreate() (*atomic.Pointer[tcloudservicev1.CreateUserGroupRequest], fakeserver.NewOption) {
	var got atomic.Pointer[tcloudservicev1.CreateUserGroupRequest]
	return &got, fakeserver.WithCreateUserGroup(func(
		_ context.Context, req *tcloudservicev1.CreateUserGroupRequest,
	) (*tcloudservicev1.CreateUserGroupResponse, error) {
		got.Store(req)
		return &tcloudservicev1.CreateUserGroupResponse{
			GroupId:        newGroupID,
			AsyncOperation: &operationv1.AsyncOperation{Id: newOpID},
		}, nil
	})
}

// recordUpdate records the UpdateUserGroup request so tests can check whether
// it was called.
func recordUpdate() (*atomic.Pointer[tcloudservicev1.UpdateUserGroupRequest], fakeserver.NewOption) {
	var got atomic.Pointer[tcloudservicev1.UpdateUserGroupRequest]
	return &got, fakeserver.WithUpdateUserGroup(func(
		_ context.Context, req *tcloudservicev1.UpdateUserGroupRequest,
	) (*tcloudservicev1.UpdateUserGroupResponse, error) {
		got.Store(req)
		return &tcloudservicev1.UpdateUserGroupResponse{}, nil
	})
}

func TestReconciler_ResourceSync_Create(t *testing.T) {
	withOrders := desired.DeepCopy()
	withOrders.Spec.Access.ProjectAccesses = []tcloudv1alpha1.ProjectAccessEntry{{
		Project: ref(projectName),
		Access:  tcloudv1alpha1.ProjectAccess{Role: tcloudv1alpha1.ProjectRoleWrite},
	}}
	ordersResolved := notCreated.DeepCopy()
	ordersResolved.Status.References.Projects = []cloudcommon.ResolvedReference{
		{Namespace: kubeNamespace, Name: projectName, ID: projectID},
	}
	withOrdersSpec := cloudSpec()
	withOrdersSpec.Access.ProjectAccesses = map[string]*tcloudidentityv1.ProjectAccess{
		projectID: {Role: tcloudidentityv1.ProjectAccess_PROJECT_ROLE_WRITE},
	}

	unresolved := notCreated.DeepCopy()
	unresolved.Status.References = tcloudv1alpha1.UserGroupReferences{}

	cases := []struct {
		name          string
		desired       *tcloudv1alpha1.UserGroup
		latest        *tcloudv1alpha1.UserGroup
		expErr        string
		expCreateSpec *tcloudidentityv1.UserGroupSpec
		expResource   cloudcommon.ResourceStatus
	}{
		{
			name:          "resolved namespace and project refs yield their ids in the create",
			desired:       withOrders,
			latest:        ordersResolved,
			expErr:        `created tcloud user group "group-new"`,
			expCreateSpec: withOrdersSpec,
			expResource:   cloudcommon.ResourceStatus{ID: newGroupID, AsyncOperationID: newOpID},
		},
		{
			name:    "unresolved namespace ref yields a wait without a create",
			desired: desired,
			latest:  unresolved,
			expErr:  "spec.access.namespaceAccesses[0].namespace (apps/payments)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			created, onCreate := recordCreate()

			got, err := runSync(tt, tc.desired, tc.latest, onCreate)

			requireRequeue(tt, err)
			require.ErrorContains(err, tc.expErr)
			if tc.expCreateSpec == nil {
				require.Nil(created.Load())
			} else {
				require.NotNil(created.Load())
				require.True(proto.Equal(tc.expCreateSpec, created.Load().GetSpec()), "%v", created.Load().GetSpec())
			}
			require.Equal(tc.expResource, statusOf(got))
		})
	}
}

// After a create, GetUserGroup returns NotFound until Temporal Cloud has
// written the user group. ResourceSync checks the create's async operation
// instead of creating the group again.
func TestReconciler_ResourceSync_NotFound(t *testing.T) {
	cases := []struct {
		name   string
		latest *tcloudv1alpha1.UserGroup
		// A zero opState leaves GetAsyncOperation unset.
		opState     operationv1.AsyncOperation_State
		expErrKind  string
		expErr      []string
		expCreated  bool
		expResource cloudcommon.ResourceStatus
	}{
		{
			name:        "fail if the create failed",
			latest:      pendingCreate,
			opState:     operationv1.AsyncOperation_STATE_FAILED,
			expErrKind:  kindTerminal,
			expErr:      []string{`creating tcloud user group "group-1" failed`, "nope"},
			expResource: pendingCreate.Status.Resource,
		},
		{
			name:        "running create yields a wait without a second create",
			latest:      pendingCreate,
			opState:     operationv1.AsyncOperation_STATE_IN_PROGRESS,
			expErrKind:  kindRequeue,
			expErr:      []string{`waiting for tcloud user group "group-1" to be created`},
			expResource: pendingCreate.Status.Resource,
		},
		{
			name:        "missing group seen before yields a new create",
			latest:      seenBefore,
			expErrKind:  kindRequeue,
			expErr:      []string{`created tcloud user group "group-new"`},
			expCreated:  true,
			expResource: cloudcommon.ResourceStatus{ID: newGroupID, AsyncOperationID: newOpID},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			created, onCreate := recordCreate()
			serverOpts := []fakeserver.NewOption{onCreate}
			if tc.opState != operationv1.AsyncOperation_STATE_UNSPECIFIED {
				serverOpts = append(serverOpts, asyncOperation(createOpID, tc.opState))
			}

			got, err := runSync(tt, desired, tc.latest, serverOpts...)

			requireErrKind(tt, tc.expErrKind, err)
			for _, msg := range tc.expErr {
				require.ErrorContains(err, msg)
			}
			require.Equal(tc.expCreated, created.Load() != nil)
			require.Equal(tc.expResource, statusOf(got))
		})
	}
}

func TestReconciler_ResourceSync_Update(t *testing.T) {
	roleChanged := desired.DeepCopy()
	roleChanged.Spec.Access.AccountAccess.Role = tcloudv1alpha1.AccountRoleRead
	roleChangedSpec := cloudSpec()
	roleChangedSpec.Access.AccountAccess.Role = tcloudidentityv1.AccountAccess_ROLE_READ

	googleGroup := active.DeepCopy()
	googleGroup.Spec = tcloudv1alpha1.UserGroupSpec{
		DisplayName: groupName,
		GoogleGroup: &tcloudv1alpha1.GoogleGroupSpec{EmailAddress: "oncall@example.com"},
	}

	cases := []struct {
		name       string
		desired    *tcloudv1alpha1.UserGroup
		latest     *tcloudv1alpha1.UserGroup
		expErrKind string
		expErr     string
		expUpdate  *tcloudservicev1.UpdateUserGroupRequest
	}{
		{
			name:       "fail if temporal cloud has a google group for a cloud group spec",
			desired:    desired,
			latest:     googleGroup,
			expErrKind: kindTerminal,
			expErr:     `tcloud user group "group-1" is a Google group but the spec is a cloud group`,
		},
		{
			name:    "matching group yields no update",
			desired: desired,
			latest:  active,
		},
		{
			name:       "changed role yields an update with the resource version",
			desired:    roleChanged,
			latest:     active,
			expErrKind: kindRequeue,
			expErr:     "waiting for update to complete",
			expUpdate: &tcloudservicev1.UpdateUserGroupRequest{
				GroupId: groupID, Spec: roleChangedSpec, ResourceVersion: "rv-1",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			updated, onUpdate := recordUpdate()

			got, err := runSync(tt, tc.desired, tc.latest, onUpdate)

			requireErrKind(tt, tc.expErrKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			if tc.expUpdate == nil {
				require.Nil(updated.Load())
			} else {
				// The cloud client sets a random async_operation_id on every
				// request, so only the fields ResourceSync sets are compared.
				req := updated.Load()
				require.NotNil(req)
				require.Equal(tc.expUpdate.GetGroupId(), req.GetGroupId())
				require.Equal(tc.expUpdate.GetResourceVersion(), req.GetResourceVersion())
				require.True(proto.Equal(tc.expUpdate.GetSpec(), req.GetSpec()), "%v", req.GetSpec())
			}
			require.Equal(tc.latest.Status, userGroupOf(got).Status, "update must not change status")
		})
	}
}

// recordMembers records the AddUserGroupMember and RemoveUserGroupMember
// requests so tests can check which one was called.
func recordMembers() (
	*atomic.Pointer[tcloudservicev1.AddUserGroupMemberRequest],
	*atomic.Pointer[tcloudservicev1.RemoveUserGroupMemberRequest],
	[]fakeserver.NewOption,
) {
	var added atomic.Pointer[tcloudservicev1.AddUserGroupMemberRequest]
	var removed atomic.Pointer[tcloudservicev1.RemoveUserGroupMemberRequest]
	return &added, &removed, []fakeserver.NewOption{
		fakeserver.WithAddUserGroupMember(func(
			_ context.Context, req *tcloudservicev1.AddUserGroupMemberRequest,
		) (*tcloudservicev1.AddUserGroupMemberResponse, error) {
			added.Store(req)
			return &tcloudservicev1.AddUserGroupMemberResponse{}, nil
		}),
		fakeserver.WithRemoveUserGroupMember(func(
			_ context.Context, req *tcloudservicev1.RemoveUserGroupMemberRequest,
		) (*tcloudservicev1.RemoveUserGroupMemberResponse, error) {
			removed.Store(req)
			return &tcloudservicev1.RemoveUserGroupMemberResponse{}, nil
		}),
	}
}

func TestReconciler_ResourceSync_Members(t *testing.T) {
	const (
		aliceName = "alice"
		aliceID   = "user-1"
		bobID     = "user-2"
	)
	// withMembers returns a copy of g with the supplied members.
	withMembers := func(
		g *tcloudv1alpha1.UserGroup, members ...cloudcommon.ResourceReferenceOrID,
	) *tcloudv1alpha1.UserGroup {
		g = g.DeepCopy()
		g.Spec.CloudGroup.Members = members
		return g
	}
	aliceResolved := func(g *tcloudv1alpha1.UserGroup) *tcloudv1alpha1.UserGroup {
		g = g.DeepCopy()
		g.Status.References.Users = []cloudcommon.ResolvedReference{
			{Namespace: kubeNamespace, Name: aliceName, ID: aliceID},
		}
		return g
	}

	cases := []struct {
		name       string
		desired    *tcloudv1alpha1.UserGroup
		latest     *tcloudv1alpha1.UserGroup
		expErrKind string
		expErr     string
		expAdded   string
		expRemoved string
	}{
		{
			name:       "member missing from temporal cloud yields an add",
			desired:    withMembers(desired, ref(aliceName)),
			latest:     aliceResolved(active),
			expErrKind: kindRequeue,
			expErr:     `added user "user-1" to tcloud user group "group-1"`,
			expAdded:   aliceID,
		},
		{
			name:       "member not in the spec yields a remove",
			desired:    withMembers(desired, ref(aliceName)),
			latest:     aliceResolved(withMembers(active, id(aliceID), id(bobID))),
			expErrKind: kindRequeue,
			expErr:     `removed user "user-2" from tcloud user group "group-1"`,
			expRemoved: bobID,
		},
		{
			name:    "matching members yield no change",
			desired: withMembers(desired, ref(aliceName), id(bobID)),
			latest:  aliceResolved(withMembers(active, id(bobID), id(aliceID))),
		},
		{
			name:       "unresolved user ref yields a wait without a change",
			desired:    withMembers(desired, ref(aliceName)),
			latest:     active,
			expErrKind: kindRequeue,
			expErr:     "spec.cloudGroup.members[0] (apps/alice)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			added, removed, serverOpts := recordMembers()

			got, err := runSync(tt, tc.desired, tc.latest, serverOpts...)

			requireErrKind(tt, tc.expErrKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			if tc.expAdded == "" {
				require.Nil(added.Load())
			} else {
				require.NotNil(added.Load())
				require.Equal(groupID, added.Load().GetGroupId())
				require.Equal(tc.expAdded, added.Load().GetMemberId().GetUserId())
			}
			if tc.expRemoved == "" {
				require.Nil(removed.Load())
			} else {
				require.NotNil(removed.Load())
				require.Equal(groupID, removed.Load().GetGroupId())
				require.Equal(tc.expRemoved, removed.Load().GetMemberId().GetUserId())
			}
			require.Equal(tc.latest.Status, userGroupOf(got).Status, "a member change must not change status")
		})
	}
}

func TestReconciler_ResourceSync_Adopt(t *testing.T) {
	adoptDesired := newAdoptUserGroup()
	googleSpec := func(email string) tcloudv1alpha1.UserGroupSpec {
		return tcloudv1alpha1.UserGroupSpec{
			DisplayName: groupName,
			GoogleGroup: &tcloudv1alpha1.GoogleGroupSpec{EmailAddress: email},
		}
	}

	// found is latest for the active cloud group to adopt.
	found := adoptDesired.DeepCopy()
	found.Spec = tcloudv1alpha1.UserGroupSpec{}.FromProto(cloudSpec())
	found.Status.Resource = cloudcommon.ResourceStatus{
		ID: groupID, Version: "rv-1", State: cloudcommon.ResourceStateActive,
	}

	googleFound := found.DeepCopy()
	googleFound.Spec = googleSpec("oncall@example.com")

	// The CRD has no SCIM group type, so a SCIM group read from Temporal Cloud
	// has neither googleGroup nor cloudGroup set.
	scimFound := found.DeepCopy()
	scimFound.Spec.CloudGroup = nil

	// linked is desired for an adoption that saved the ID but not adopted-on.
	linked := adoptDesired.DeepCopy()
	linked.Status.Resource.ID = groupID

	adopted := linked.DeepCopy()
	adopted.Annotations[cloudcommon.AnnotationKeyAdoptedOn] = "2026-11-03T12:00:00Z"

	// gone is latest for a group deleted outside of the operator.
	gone := adoptDesired.DeepCopy()

	// goneAfterSeen is latest for a group that GetUserGroup returned before
	// but no longer finds. A group that wasn't adopted is created again here.
	goneAfterSeen := adoptDesired.DeepCopy()
	goneAfterSeen.Status.Resource.ID = groupID

	// adoptedFound is both desired and latest once adoption has saved the
	// spec from Temporal Cloud into the CR.
	adoptedFound := found.DeepCopy()
	adoptedFound.Annotations[cloudcommon.AnnotationKeyAdoptedOn] = "2026-11-03T12:00:00Z"

	wantsCloudGroup := adoptDesired.DeepCopy()
	wantsCloudGroup.Spec = newUserGroup().Spec

	wantsOtherEmail := adoptDesired.DeepCopy()
	wantsOtherEmail.Spec = googleSpec("payments@example.com")

	// Empty exp fields mean no error, no ID saved and an empty spec. No case
	// sets a CreateUserGroup or UpdateUserGroup handler, so a create or update
	// would fail with an error the case doesn't expect.
	cases := []struct {
		name       string
		desired    *tcloudv1alpha1.UserGroup
		latest     *tcloudv1alpha1.UserGroup
		expKind    string
		expErr     string
		expID      string
		expAdopted bool
		expSpec    tcloudv1alpha1.UserGroupSpec
	}{
		{
			name:    "a half-finished adoption's user group is gone, so it requeues without creating one",
			desired: linked,
			latest:  gone,
			expKind: kindRequeue,
			expErr:  `no tcloud user group with ID "group-1" to adopt`,
			expID:   groupID,
		},
		{
			name:       "an adopted user group is gone, so it stops without recreating it",
			desired:    adopted,
			latest:     gone,
			expKind:    kindTerminal,
			expErr:     "no longer exists in Temporal Cloud",
			expID:      groupID,
			expAdopted: true,
		},
		{
			name:       "an adopted user group seen before is gone, so it stops without recreating it",
			desired:    adopted,
			latest:     goneAfterSeen,
			expKind:    kindTerminal,
			expErr:     "no longer exists in Temporal Cloud",
			expID:      groupID,
			expAdopted: true,
		},
		{
			name:    "the found user group is a SCIM group, so it isn't adopted",
			desired: adoptDesired,
			latest:  scimFound,
			expKind: kindTerminal,
			expErr:  `can't adopt tcloud user group "group-1": it is a SCIM group`,
		},
		{
			name:    "the found user group's type doesn't match the CR's, so it isn't adopted",
			desired: wantsCloudGroup,
			latest:  googleFound,
			expKind: kindTerminal,
			expErr:  "which is a Google group but the spec is a cloud group",
			expSpec: wantsCloudGroup.Spec,
		},
		{
			name:    "the found Google group's email doesn't match the CR's, so it isn't adopted",
			desired: wantsOtherEmail,
			latest:  googleFound,
			expKind: kindTerminal,
			expErr:  `which is the Google group "oncall@example.com" but spec.googleGroup.emailAddress is "payments@example.com"`,
			expSpec: wantsOtherEmail.Spec,
		},
		{
			name:       "the found cloud group is active, so it's adopted with its spec from temporal cloud",
			desired:    adoptDesired,
			latest:     found,
			expID:      groupID,
			expAdopted: true,
			expSpec:    found.Spec,
		},
		{
			name:       "the found Google group is active, so it's adopted with its spec from temporal cloud",
			desired:    adoptDesired,
			latest:     googleFound,
			expID:      groupID,
			expAdopted: true,
			expSpec:    googleFound.Spec,
		},
		{
			name:       "an adopted user group matches temporal cloud, so nothing is sent",
			desired:    adoptedFound,
			latest:     adoptedFound,
			expID:      groupID,
			expAdopted: true,
			expSpec:    found.Spec,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)

			got, err := runSync(tt, tc.desired, tc.latest)

			requireErrKind(tt, tc.expKind, err)
			if tc.expErr != "" {
				require.ErrorContains(err, tc.expErr)
			}
			gotRes := got.(types.Resource)
			require.Equal(tc.expID, gotRes.ResourceStatus().ID)
			require.Equal(tc.expAdopted, gotRes.IsAdopted())
			require.Equal(tc.expSpec, userGroupOf(got).Spec)
		})
	}
}
