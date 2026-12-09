package connectivityrule

import (
	"fmt"

	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// adoptCheck returns the check that the connectivity rule found in Temporal
// Cloud must pass before `desired` adopts it. projectID is the resolved ID of
// `desired`'s spec.project, or empty when it has none.
func adoptCheck(
	desired *tcloudv1alpha1.ConnectivityRule,
	projectID string,
) func(latest types.Resource) error {
	return func(latest types.Resource) error {
		found := latest.CR().(*tcloudv1alpha1.ConnectivityRule)
		foundID := found.Status.Resource.ID

		if msg, mismatch := projectMismatch(projectID, found); mismatch {
			return fmt.Errorf("can't adopt tcloud connectivity rule %q, which %s", foundID, msg)
		}

		// A spec always sets public or private, so neither being set means
		// the CR left the spec out and adopting fills it in.
		if desired.Spec.Public == nil && desired.Spec.Private == nil {
			return nil
		}
		// Temporal Cloud can't update a rule, so the operator could never
		// make a different spec match.
		if msg, mismatch := specMismatch(desired.Spec, found.Spec); mismatch {
			return fmt.Errorf("can't adopt tcloud connectivity rule %q, which %s", foundID, msg)
		}
		return nil
	}
}
