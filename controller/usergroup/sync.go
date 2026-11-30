package usergroup

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	ctrlerrors "github.com/temporalio/kube-temporal/pkg/controller/errors"
	ctrlreqlog "github.com/temporalio/kube-temporal/pkg/controller/request/log"
	"github.com/temporalio/kube-temporal/pkg/controller/requeue"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	tcloudidentityv1 "go.temporal.io/cloud-sdk/api/identity/v1"
	"google.golang.org/protobuf/proto"

	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/reconciler/adoption"
	"github.com/temporalio/cloud-operator/pkg/resource/reference"
	"github.com/temporalio/cloud-operator/pkg/temporal/cloud"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// ResourceSync creates the Temporal Cloud user group if it doesn't exist yet,
// and otherwise updates it to match `desired`. It returns a copy of `latest`
// with any status changes.
//
// `desired` is NEVER mutated.
// `latest` is NEVER mutated.
func (r *Reconciler) ResourceSync(
	ctx context.Context,
	desired kttypes.Resource,
	latest kttypes.Resource,
) (kttypes.Resource, error) {
	var err error
	log := ctrlreqlog.FromContext(ctx)
	exit := log.Trace("resource.sync")
	defer func() {
		exit(err)
	}()

	desiredRes := desired.(types.Resource)
	if adoption.Wanted(desiredRes) {
		var adopted kttypes.Resource
		adopted, err = adoption.Adopt(
			desiredRes, latest.(types.Resource), resourceKind, time.Now(),
			adoptCheck(desired.CR().(*tcloudv1alpha1.UserGroup)),
		)
		return adopted, err
	}

	updated := latest.DeepCopy()

	tcc, err := r.CloudClientFor(ctx, desired)
	if err != nil {
		return updated, fmt.Errorf("failed getting tcloud client: %w", err)
	}

	desiredGroup := desired.CR().(*tcloudv1alpha1.UserGroup)
	latestGroup := latest.CR().(*tcloudv1alpha1.UserGroup)

	// Creating or updating the group needs an ID for each ref in the spec.
	if err = checkReferences(desiredGroup, latestGroup.Status.References); err != nil {
		return updated, err
	}

	updatedGroup := updated.CR().(*tcloudv1alpha1.UserGroup)
	switch {
	case !latest.(types.Resource).PreviouslyReconciled():
		if err = adoption.CheckNotRecreated(desiredRes, resourceKind); err != nil {
			return adoption.Unchanged(desiredRes), err
		}
		err = createUserGroup(ctx, tcc, desiredGroup, updatedGroup)
		return updated, err
	case latestGroup.Status.Resource.State == "":
		// In this case ResourceLatest kept the ID, but GetUserGroup returned NotFound.
		// This is either a CREATE operation that hasn't finished yet or
		// the user group was deleted outside of the operator, and it is
		// created again.
		//
		// An adopted group was never created by the operator, so it is gone
		// and isn't created again.
		if err = adoption.CheckNotRecreated(desiredRes, resourceKind); err != nil {
			return adoption.Unchanged(desiredRes), err
		}
		if opID := latestGroup.Status.Resource.AsyncOperationID; opID != "" {
			if err = checkCreate(ctx, tcc, latestGroup.Status.Resource.ID, opID); err != nil {
				return updated, err
			}
		}
		err = createUserGroup(ctx, tcc, desiredGroup, updatedGroup)
		return updated, err
	}

	err = updateUserGroup(ctx, tcc, desiredGroup, latestGroup)
	return updated, err
}

// createUserGroup creates the Temporal Cloud user group for the supplied
// `desired` CR and saves its ID and async operation ID in `updated`.
//
// `desired` is NEVER mutated.
func createUserGroup(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	desired *tcloudv1alpha1.UserGroup,
	updated *tcloudv1alpha1.UserGroup, // mutated by this function
) error {
	resp, err := tcc.CreateUserGroup(ctx, &tcloudservicev1.CreateUserGroupRequest{
		Spec: desired.Spec.ToProto(desired.Namespace, updated.Status.References),
	})
	if err != nil {
		return cloud.CallError("creating tcloud user group", err)
	}

	// GetUserGroup returns NotFound until the create finishes. The operation ID
	// lets the next reconcile wait instead of creating a second group.
	updated.Status.Resource.ID = resp.GetGroupId()
	updated.Status.Resource.AsyncOperationID = resp.GetAsyncOperation().GetId()
	return requeue.NeededAfter(
		fmt.Errorf("created tcloud user group %q, waiting for the group to be created", resp.GetGroupId()),
		requeue.DefaultRequeueAfterDuration,
	)
}

// checkCreate checks the async operation that createUserGroup saved for a
// group that GetUserGroup didn't find. It returns nil once the create has
// finished, which means the group was deleted afterwards.
func checkCreate(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	groupID string,
	opID string,
) error {
	err := cloud.CheckAsyncOperation(ctx, tcc, opID)
	if errors.Is(err, cloud.ErrAsyncOperationFailed) {
		return fmt.Errorf("creating tcloud user group %q failed: %w", groupID, err)
	}
	var pending *requeue.RequeueNeededAfter
	if errors.As(err, &pending) {
		return requeue.NeededAfter(
			fmt.Errorf(
				"waiting for tcloud user group %q to be created (async operation %s)",
				groupID, opID,
			),
			requeue.DefaultRequeueAfterDuration,
		)
	}
	return err
}

// updateUserGroup makes at most one Temporal Cloud call to move an existing
// user group toward the desired state. An update starts an async operation,
// so after it, we requeue and let the next reconcile observe the result.
func updateUserGroup(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	desired *tcloudv1alpha1.UserGroup,
	latest *tcloudv1alpha1.UserGroup,
) error {
	resourceID := latest.Status.Resource.ID
	err := cloud.RequireActive(resourceKind, resourceID, latest.Status.Resource.State)
	if err != nil {
		return err
	}

	want := desired.Spec.ToProto(desired.Namespace, latest.Status.References)
	// latest's spec comes from Temporal Cloud, so every reference in it is
	// already an ID.
	var none tcloudv1alpha1.UserGroupReferences
	got := latest.Spec.ToProto(latest.Namespace, none)

	// Temporal Cloud does not allow changing a user group's type. The spec can't change
	// it either (CEL), so a mismatch means the group isn't the one the spec describes.
	if msg, mismatch := groupTypeMismatch(want, got); mismatch {
		return ctrlerrors.NewTerminalError(
			fmt.Errorf(
				"%w: tcloud user group %q %s",
				ctrlerrors.ErrResourceSync, resourceID, msg,
			),
		)
	}

	if !proto.Equal(want, got) {
		_, err = tcc.UpdateUserGroup(ctx, &tcloudservicev1.UpdateUserGroupRequest{
			GroupId:         resourceID,
			Spec:            want,
			ResourceVersion: latest.Status.Resource.Version,
		})
		if err != nil {
			return cloud.CallError("updating tcloud user group", err)
		}
		return requeue.NeededAfter(
			fmt.Errorf("updated tcloud user group %q, waiting for update to complete", resourceID),
			requeue.DefaultRequeueAfterDuration,
		)
	}
	return syncMembers(ctx, tcc, desired, latest)
}

// syncMembers adds or removes at most one member, so the group's members move
// toward the Users in the spec. Temporal Cloud marks the group Updating for
// each change and rejects another change until it is Active again.
func syncMembers(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	desired *tcloudv1alpha1.UserGroup,
	latest *tcloudv1alpha1.UserGroup,
) error {
	groupID := latest.Status.Resource.ID
	want := desired.Spec.MemberIDs(desired.Namespace, latest.Status.References)
	// latest's members come from Temporal Cloud, so each one is already an ID.
	var none tcloudv1alpha1.UserGroupReferences
	got := latest.Spec.MemberIDs(latest.Namespace, none)

	for _, userID := range want {
		if !slices.Contains(got, userID) {
			return addMember(ctx, tcc, groupID, userID)
		}
	}
	for _, userID := range got {
		if !slices.Contains(want, userID) {
			return removeMember(ctx, tcc, groupID, userID)
		}
	}
	return nil
}

// addMember adds the user to the Temporal Cloud user group.
func addMember(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	groupID string,
	userID string,
) error {
	_, err := tcc.AddUserGroupMember(ctx, &tcloudservicev1.AddUserGroupMemberRequest{
		GroupId:  groupID,
		MemberId: userMemberID(userID),
	})
	if err != nil {
		return cloud.CallError(fmt.Sprintf("adding user %q to tcloud user group", userID), err)
	}
	return requeue.NeededAfter(
		fmt.Errorf("added user %q to tcloud user group %q, waiting for update to complete", userID, groupID),
		requeue.DefaultRequeueAfterDuration,
	)
}

// removeMember removes the user from the Temporal Cloud user group.
func removeMember(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	groupID string,
	userID string,
) error {
	_, err := tcc.RemoveUserGroupMember(ctx, &tcloudservicev1.RemoveUserGroupMemberRequest{
		GroupId:  groupID,
		MemberId: userMemberID(userID),
	})
	if err != nil {
		return cloud.CallError(fmt.Sprintf("removing user %q from tcloud user group", userID), err)
	}
	return requeue.NeededAfter(
		fmt.Errorf("removed user %q from tcloud user group %q, waiting for update to complete", userID, groupID),
		requeue.DefaultRequeueAfterDuration,
	)
}

func userMemberID(userID string) *tcloudidentityv1.UserGroupMemberId {
	return &tcloudidentityv1.UserGroupMemberId{
		MemberType: &tcloudidentityv1.UserGroupMemberId_UserId{UserId: userID},
	}
}

// groupTypeMismatch reports whether the group type or Google group email
// Temporal Cloud reports differs from the desired one, and describes how.
func groupTypeMismatch(want, got *tcloudidentityv1.UserGroupSpec) (string, bool) {
	if groupTypeOf(want) != groupTypeOf(got) {
		return fmt.Sprintf("is a %s but the spec is a %s", groupTypeOf(got), groupTypeOf(want)), true
	}
	if w, g := want.GetGoogleGroup().GetEmailAddress(),
		got.GetGoogleGroup().GetEmailAddress(); w != g {
		return fmt.Sprintf(
			"is the Google group %q but spec.googleGroup.emailAddress is %q", g, w,
		), true
	}
	return "", false
}

// groupTypeOf describes the group type of a Temporal Cloud UserGroupSpec.
func groupTypeOf(spec *tcloudidentityv1.UserGroupSpec) string {
	switch {
	case spec.GetGoogleGroup() != nil:
		return "Google group"
	case spec.GetCloudGroup() != nil:
		return "cloud group"
	default:
		// The CRD has no SCIM group type, so FromProto and ToProto leave the
		// type unset for a SCIM group read from Temporal Cloud.
		return "SCIM group"
	}
}

// checkReferences checks the refs in the spec before anything is sent to
// Temporal Cloud.
func checkReferences(
	cr *tcloudv1alpha1.UserGroup,
	refs tcloudv1alpha1.UserGroupReferences,
) error {
	check := reference.NewCheck(cr.Namespace)
	for _, nr := range namespaceRefs(cr.Spec) {
		id, _ := refs.NamespaceID(*nr.refOrID.Ref, cr.Namespace)
		check.Pending(nr.path, nr.refOrID, id)
	}
	for _, pr := range projectRefs(cr.Spec) {
		id, _ := refs.ProjectID(*pr.refOrID.Ref, cr.Namespace)
		check.Pending(pr.path, pr.refOrID, id)
	}
	for _, ur := range userRefs(cr.Spec) {
		id, _ := refs.UserID(*ur.refOrID.Ref, cr.Namespace)
		check.Pending(ur.path, ur.refOrID, id)
	}

	if a := cr.Spec.Access.AccountAccess; a != nil {
		for i, customRole := range a.CustomRoles {
			check.Unsupported(fmt.Sprintf("spec.access.accountAccess.customRoles[%d]", i), customRole)
		}
	}
	if err := checkDuplicateNamespaces(cr, refs); err != nil {
		return err
	}
	if err := checkDuplicateProjects(cr, refs); err != nil {
		return err
	}
	return check.Err()
}

// checkDuplicateNamespaces returns a terminal error when two namespace accesses
// in the spec refer to the same Temporal Cloud namespace.
func checkDuplicateNamespaces(
	cr *tcloudv1alpha1.UserGroup,
	refs tcloudv1alpha1.UserGroupReferences,
) error {
	entries := cr.Spec.Access.NamespaceAccesses
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.Namespace.ID
		if e.Namespace.Ref != nil {
			ids[i], _ = refs.NamespaceID(*e.Namespace.Ref, cr.Namespace)
		}
	}
	return checkDuplicateIDs("spec.access.namespaceAccesses", "namespace", ids)
}

// checkDuplicateProjects returns a terminal error when two project accesses in
// the spec refer to the same Temporal Cloud project.
func checkDuplicateProjects(
	cr *tcloudv1alpha1.UserGroup,
	refs tcloudv1alpha1.UserGroupReferences,
) error {
	entries := cr.Spec.Access.ProjectAccesses
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.Project.ID
		if e.Project.Ref != nil {
			ids[i], _ = refs.ProjectID(*e.Project.Ref, cr.Namespace)
		}
	}
	return checkDuplicateIDs("spec.access.projectAccesses", "project", ids)
}

// checkDuplicateIDs returns a terminal error when two entries of the list at
// path have the same Temporal Cloud ID.
func checkDuplicateIDs(path, field string, ids []string) error {
	seen := map[string]int{}
	for i, id := range ids {
		if id == "" {
			continue
		}
		if first, ok := seen[id]; ok {
			return ctrlerrors.NewTerminalError(
				fmt.Errorf(
					"%w: %s[%d].%s and %s[%d].%s both refer to tcloud %s %q",
					ctrlerrors.ErrResourceSync, path, first, field, path, i, field, field, id,
				),
			)
		}
		seen[id] = i
	}
	return nil
}
