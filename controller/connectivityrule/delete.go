package connectivityrule

import (
	"context"
	"errors"
	"fmt"

	ctrlreqlog "github.com/temporalio/kube-temporal/pkg/controller/request/log"
	"github.com/temporalio/kube-temporal/pkg/controller/requeue"
	"github.com/temporalio/kube-temporal/pkg/kube/condition"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/reconciler/deletion"
	"github.com/temporalio/cloud-operator/pkg/temporal/cloud"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// ResourceDelete deletes the Temporal Cloud connectivity rule for the supplied
// [types.Resource], unless its deletion policy is retain. It returns nil once
// the rule is gone, and an error while the delete is in progress or has
// failed.
//
// `original` is NEVER mutated.
func (r *Reconciler) ResourceDelete(
	ctx context.Context,
	original kttypes.Resource,
) (kttypes.Resource, error) {
	var err error
	log := ctrlreqlog.FromContext(ctx)
	exit := log.Trace("resource.delete")
	defer func() {
		exit(err)
	}()

	latest := original.DeepCopy().(types.Resource)

	if !latest.PreviouslyReconciled() {
		// The CR was deleted before the operator created a rule in Temporal
		// Cloud, so there's nothing to delete.
		//
		// TODO: this misses a rule whose create succeeded but whose ID was
		// never saved (see createConnectivityRule). Once crash recovery
		// exists, look that rule up here too, so it isn't left behind in
		// Temporal Cloud.
		return latest, nil
	}

	var retain bool
	if retain, err = deletion.CheckPolicy(ctx, latest, resourceKind); err != nil || retain {
		return latest, err
	}

	tcc, err := r.CloudClientFor(ctx, latest)
	if err != nil {
		err = fmt.Errorf("failed getting tcloud client: %w", err)
		return latest, err
	}

	cr := latest.CR().(*tcloudv1alpha1.ConnectivityRule)
	var done bool
	if done, err = deletion.CheckPrevious(
		ctx, tcc, latest, &cr.Status.Resource, resourceKind,
	); done {
		return latest, err
	}

	// GetConnectivityRule can return NotFound until a create finishes.
	// Deleting before then would find nothing and remove the CR, and the rule
	// created afterwards would be left behind in Temporal Cloud.
	if opID := cr.Status.Resource.AsyncOperationID; cr.Status.Resource.State == "" && opID != "" {
		err = checkCreate(ctx, tcc, latest.ResourceID(), opID)
		if errors.Is(err, cloud.ErrAsyncOperationFailed) {
			// The create failed, so there's no rule to delete.
			err = nil
			return latest, err
		}
		if err != nil {
			return latest, err
		}
	}

	err = deleteConnectivityRule(ctx, tcc, latest)
	return latest, err
}

// deleteConnectivityRule deletes the connectivity rule in Temporal Cloud and
// saves the delete's async operation in status.
func deleteConnectivityRule(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	latest types.Resource,
) error {
	cr := latest.CR().(*tcloudv1alpha1.ConnectivityRule)
	resourceID := latest.ResourceID()

	// Read the rule for its current state and resource version.
	getResp, err := tcc.GetConnectivityRule(ctx, &tcloudservicev1.GetConnectivityRuleRequest{
		ConnectivityRuleId: resourceID,
	})
	if status.Code(err) == codes.NotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed getting tcloud connectivity rule %s: %w", resourceID, err)
	}
	rule := getResp.GetConnectivityRule()

	var state cloudcommon.ResourceState
	state.FromProto(rule.GetState())
	if err = deletion.CheckInFlight(&cr.Status.Resource, state, resourceKind, resourceID); err != nil {
		return err
	}

	resp, err := tcc.DeleteConnectivityRule(ctx, &tcloudservicev1.DeleteConnectivityRuleRequest{
		ConnectivityRuleId: resourceID,
		ResourceVersion:    rule.GetResourceVersion(),
	})
	if status.Code(err) == codes.NotFound {
		return nil
	}
	if err != nil {
		err = fmt.Errorf("failed deleting tcloud connectivity rule %s: %w", resourceID, err)
		condition.SetStalled(
			latest, metav1.ConditionTrue, err.Error(), cloudcommon.ReasonResourceDeleteFailed,
		)
		return err
	}

	cr.Status.Resource.State = cloudcommon.ResourceStateDeleting
	cr.Status.Resource.AsyncOperationID = resp.GetAsyncOperation().GetId()
	return requeue.NeededAfter(
		fmt.Errorf(
			"deleting tcloud connectivity rule %s (async operation %s)",
			resourceID, cr.Status.Resource.AsyncOperationID,
		),
		requeue.DefaultRequeueAfterDuration,
	)
}
