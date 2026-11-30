package user

import (
	"fmt"

	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// adoptCheck returns the check that the User found in Temporal Cloud must
// pass before `desired` adopts it.
func adoptCheck(desired *tcloudv1alpha1.User) func(latest types.Resource) error {
	return func(latest types.Resource) error {
		found := latest.CR().(*tcloudv1alpha1.User)
		foundID := found.Status.Resource.ID

		// Adopting saves the user's spec to the CR, and the CRD doesn't allow
		// the Owner role, so the API server would reject it.
		if isAccountOwner(found) {
			return fmt.Errorf("can't adopt tcloud user %q: it is an account Owner", foundID)
		}

		// A CR's email can't change after creation, so adopting a different
		// user would link the CR to the wrong person for good.
		if email := desired.Spec.Email; email != "" && email != found.Spec.Email {
			return fmt.Errorf(
				"can't adopt tcloud user %q: its email %q doesn't match the CR's email %q",
				foundID, found.Spec.Email, email,
			)
		}
		return nil
	}
}

// isAccountOwner reports whether the user has the account Owner role.
func isAccountOwner(u *tcloudv1alpha1.User) bool {
	accountAccess := u.Spec.Access.AccountAccess
	return accountAccess != nil && accountAccess.Role == tcloudv1alpha1.AccountRoleOwner
}
