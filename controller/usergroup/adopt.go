package usergroup

import (
	"fmt"

	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// adoptCheck returns the check that the User Group found in Temporal Cloud
// must pass before `desired` adopts it.
func adoptCheck(desired *tcloudv1alpha1.UserGroup) func(latest types.Resource) error {
	return func(latest types.Resource) error {
		found := latest.CR().(*tcloudv1alpha1.UserGroup)
		foundID := found.Status.Resource.ID

		// Adopting saves the group's spec to the CR. The CRD has no SCIM group
		// type and requires googleGroup or cloudGroup, so the API server would
		// reject it.
		if found.Spec.GoogleGroup == nil && found.Spec.CloudGroup == nil {
			return fmt.Errorf("can't adopt tcloud user group %q: it is a SCIM group", foundID)
		}

		// A spec always sets googleGroup or cloudGroup, so neither being set
		// means the CR left the spec out.
		//
		// Temporal Cloud can't change a group's type or Google group email, so if
		// the CR's spec has a different type or email than the group in Cloud, the
		// operator could never make them match.
		if desired.Spec.GoogleGroup == nil && desired.Spec.CloudGroup == nil {
			return nil
		}
		var none tcloudv1alpha1.UserGroupReferences
		want := desired.Spec.ToProto(desired.Namespace, none)
		got := found.Spec.ToProto(found.Namespace, none)
		if msg, mismatch := groupTypeMismatch(want, got); mismatch {
			return fmt.Errorf("can't adopt tcloud user group %q, which %s", foundID, msg)
		}
		return nil
	}
}
