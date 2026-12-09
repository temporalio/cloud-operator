package connectivityrule

import (
	"context"
	"fmt"

	ctrlreqlog "github.com/temporalio/kube-temporal/pkg/controller/request/log"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// ResourceLatest returns a copy of the supplied [types.Resource] with the
// latest observed state of the Temporal Cloud connectivity rule.
//
// `current` is NEVER mutated.
func (r *Reconciler) ResourceLatest(
	ctx context.Context,
	current kttypes.Resource,
) (kttypes.Resource, error) {
	var err error
	log := ctrlreqlog.FromContext(ctx)
	exit := log.Trace("resource.latest")
	defer func() {
		exit(err)
	}()

	latest := current.DeepCopy().(types.Resource)

	tcc, err := r.CloudClientFor(ctx, current)
	if err != nil {
		return latest, fmt.Errorf("failed getting tcloud client: %w", err)
	}

	cr := latest.CR().(*tcloudv1alpha1.ConnectivityRule)

	var resp *tcloudservicev1.GetConnectivityRuleResponse
	switch {
	case latest.PreviouslyReconciled():
		resp, err = tcc.GetConnectivityRule(ctx, &tcloudservicev1.GetConnectivityRuleRequest{
			ConnectivityRuleId: latest.ResourceID(),
		})
		if status.Code(err) == codes.NotFound {
			// Either the rule was deleted outside of the operator or its
			// create hasn't finished yet. GetConnectivityRule can't tell these
			// apart, so ResourceSync decides.
			err = nil
		} else if err != nil {
			return latest, fmt.Errorf("failed getting tcloud connectivity rule: %w", err)
		}
	case latest.AdoptionPolicy() == cloudcommon.AdoptionPolicyAdopt:
		resourceID := latest.ResourceID()
		resp, err = tcc.GetConnectivityRule(ctx, &tcloudservicev1.GetConnectivityRuleRequest{
			ConnectivityRuleId: resourceID,
		})
		// The operator didn't create this rule, so NotFound means there's
		// nothing to adopt. Without an error the controller would see no
		// difference from the annotations-only CR and report success.
		if status.Code(err) == codes.NotFound {
			err = fmt.Errorf("no tcloud connectivity rule with ID %q to adopt", resourceID)
			return latest, err
		}
		if err != nil {
			return latest, fmt.Errorf(
				"failed getting tcloud connectivity rule %q to adopt: %w", resourceID, err,
			)
		}
	}

	rule := resp.GetConnectivityRule()
	if rule == nil {
		// The rule does not exist in Temporal Cloud, so empty the spec and
		// status. The ID is kept so ResourceSync doesn't create a second rule
		// while the first create is still running.
		var resource cloudcommon.ResourceStatus
		resource.ID = cr.Status.Resource.ID
		if cr.Status.Resource.State == "" {
			resource.AsyncOperationID = cr.Status.Resource.AsyncOperationID
		}
		cr.Spec = tcloudv1alpha1.ConnectivityRuleSpec{}
		cr.Status = tcloudv1alpha1.ConnectivityRuleStatus{Resource: resource}
		return latest, nil
	}

	*cr = *cr.FromProto(rule)
	return latest, nil
}
