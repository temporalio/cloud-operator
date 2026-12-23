package connectivityrule

import (
	"context"
	"errors"
	"fmt"
	"time"

	ctrlerrors "github.com/temporalio/kube-temporal/pkg/controller/errors"
	ctrlreqlog "github.com/temporalio/kube-temporal/pkg/controller/request/log"
	"github.com/temporalio/kube-temporal/pkg/controller/requeue"
	kttypes "github.com/temporalio/kube-temporal/pkg/types"
	tcloudservicev1 "go.temporal.io/cloud-sdk/api/cloudservice/v1"
	"k8s.io/apimachinery/pkg/api/equality"

	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	"github.com/temporalio/cloud-operator/pkg/reconciler/adoption"
	"github.com/temporalio/cloud-operator/pkg/resource/reference"
	"github.com/temporalio/cloud-operator/pkg/temporal/cloud"
	"github.com/temporalio/cloud-operator/pkg/types"
)

// ResourceSync creates the Temporal Cloud connectivity rule if it doesn't
// exist yet, and otherwise checks that it matches `desired`. Temporal Cloud
// can't update a connectivity rule, so ResourceSync never changes an existing
// one. It returns a copy of `latest` with any status changes.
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
	desiredRule := desired.CR().(*tcloudv1alpha1.ConnectivityRule)

	if adoption.Wanted(desiredRes) {
		var projectID string
		projectID, err = r.resolveProjectID(ctx, desiredRule)
		if err != nil {
			return adoption.Unchanged(desiredRes), err
		}
		var adopted kttypes.Resource
		adopted, err = adoption.Adopt(
			desiredRes, latest.(types.Resource), resourceKind, time.Now(),
			adoptCheck(desiredRule, projectID),
		)
		return adopted, err
	}

	updated := latest.DeepCopy()

	tcc, err := r.CloudClientFor(ctx, desired)
	if err != nil {
		return updated, fmt.Errorf("failed getting tcloud client: %w", err)
	}

	latestRule := latest.CR().(*tcloudv1alpha1.ConnectivityRule)
	updatedRule := updated.CR().(*tcloudv1alpha1.ConnectivityRule)
	switch {
	case !latest.(types.Resource).PreviouslyReconciled():
		if err = adoption.CheckNotRecreated(desiredRes, resourceKind); err != nil {
			return adoption.Unchanged(desiredRes), err
		}
		err = r.createConnectivityRule(ctx, tcc, desiredRule, updatedRule)
		return updated, err
	case latestRule.Status.Resource.State == "":
		// ResourceLatest kept the ID, but GetConnectivityRule returned
		// NotFound. Either the create hasn't finished yet, or the rule was
		// deleted outside of the operator and is created again with a new ID.
		//
		// An adopted rule was never created by the operator, so it is gone
		// and isn't created again.
		if err = adoption.CheckNotRecreated(desiredRes, resourceKind); err != nil {
			return adoption.Unchanged(desiredRes), err
		}
		if opID := latestRule.Status.Resource.AsyncOperationID; opID != "" {
			if err = checkCreate(ctx, tcc, latestRule.Status.Resource.ID, opID); err != nil {
				return updated, err
			}
		}
		err = r.createConnectivityRule(ctx, tcc, desiredRule, updatedRule)
		return updated, err
	}

	err = r.checkConnectivityRule(ctx, desiredRule, latestRule)
	return updated, err
}

// createConnectivityRule creates the Temporal Cloud connectivity rule for the
// supplied `desired` CR and saves its ID and async operation ID in `updated`.
//
// TODO: a rule whose create succeeded but whose ID was never saved, for
// example because the operator restarted in between, is missed and a second
// rule is created. A rule has no name to look it up by.
//
// `desired` is NEVER mutated.
func (r *Reconciler) createConnectivityRule(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	desired *tcloudv1alpha1.ConnectivityRule,
	updated *tcloudv1alpha1.ConnectivityRule, // mutated by this function
) error {
	projectID, err := r.resolveProjectID(ctx, desired)
	if err != nil {
		return err
	}

	resp, err := tcc.CreateConnectivityRule(ctx, &tcloudservicev1.CreateConnectivityRuleRequest{
		Spec:      desired.Spec.ToProto(),
		ProjectId: projectID,
	})
	if err != nil {
		return cloud.CallError("creating tcloud connectivity rule", err)
	}

	// GetConnectivityRule can return NotFound until the create finishes. The
	// operation ID lets the next reconcile wait instead of creating a second
	// rule.
	updated.Status.Resource.ID = resp.GetConnectivityRuleId()
	updated.Status.Resource.AsyncOperationID = resp.GetAsyncOperation().GetId()
	return requeue.NeededAfter(
		fmt.Errorf(
			"created tcloud connectivity rule %q, waiting for activation",
			resp.GetConnectivityRuleId(),
		),
		requeue.DefaultRequeueAfterDuration,
	)
}

// checkCreate checks the async operation that createConnectivityRule saved
// for a rule that GetConnectivityRule didn't find. It returns nil once the
// create has finished, which means the rule was deleted afterwards.
func checkCreate(
	ctx context.Context,
	tcc tcloudservicev1.CloudServiceClient,
	ruleID string,
	opID string,
) error {
	err := cloud.CheckAsyncOperation(ctx, tcc, opID)
	if errors.Is(err, cloud.ErrAsyncOperationFailed) {
		return fmt.Errorf("creating tcloud connectivity rule %q failed: %w", ruleID, err)
	}
	var pending *requeue.RequeueNeededAfter
	if errors.As(err, &pending) {
		return requeue.NeededAfter(
			fmt.Errorf(
				"waiting for tcloud connectivity rule %q to be created (async operation %s)",
				ruleID, opID,
			),
			requeue.DefaultRequeueAfterDuration,
		)
	}
	return err
}

// checkConnectivityRule returns an error until the existing Temporal Cloud
// rule is Active, and a terminal error when it doesn't match `desired`.
func (r *Reconciler) checkConnectivityRule(
	ctx context.Context,
	desired *tcloudv1alpha1.ConnectivityRule,
	latest *tcloudv1alpha1.ConnectivityRule,
) error {
	resourceID := latest.Status.Resource.ID

	// The rule could be in another project when the referenced Project was
	// recreated. A Project that isn't Active yet can't be compared.
	projectID, err := r.resolveProjectID(ctx, desired)
	if err != nil && !errors.Is(err, reference.ErrNotReady) {
		return err
	}
	if msg, mismatch := projectMismatch(projectID, latest); mismatch {
		return ctrlerrors.NewTerminalError(
			fmt.Errorf("%w: tcloud connectivity rule %q: %s", ctrlerrors.ErrResourceSync, resourceID, msg),
		)
	}

	// The spec can't change (CEL) and Temporal Cloud can't update a rule, so
	// a mismatch can't be fixed by the operator.
	if msg, mismatch := specMismatch(desired.Spec, latest.Spec); mismatch {
		return ctrlerrors.NewTerminalError(
			fmt.Errorf(
				"%w: tcloud connectivity rule %q: %s, delete this CR and create a new one",
				ctrlerrors.ErrResourceSync, resourceID, msg,
			),
		)
	}

	return cloud.RequireActive(resourceKind, resourceID, latest.Status.Resource.State)
}

// resolveProjectID returns the Temporal Cloud ID of the Project in the CR's
// spec, or an empty string when the spec has none. While a referenced Project
// isn't Active yet, it returns a requeue error that wraps
// [reference.ErrNotReady].
func (r *Reconciler) resolveProjectID(
	ctx context.Context,
	cr *tcloudv1alpha1.ConnectivityRule,
) (string, error) {
	if cr.Spec.Project == nil {
		return "", nil
	}
	id, err := reference.ResolveProjectID(ctx, r.KubeReader(), cr.Namespace, *cr.Spec.Project)
	if errors.Is(err, reference.ErrNotReady) {
		check := reference.NewCheck(cr.Namespace)
		check.Pending("spec.project", *cr.Spec.Project, "")
		return "", fmt.Errorf("%w: %w", reference.ErrNotReady, check.Err())
	}
	return id, err
}

// projectMismatch reports whether the Project that Temporal Cloud reports for
// `found` differs from projectID, and describes how. An empty projectID
// matches any Project, because a spec without one leaves the choice to
// Temporal Cloud.
func projectMismatch(projectID string, found *tcloudv1alpha1.ConnectivityRule) (string, bool) {
	got := found.Status.References.Project
	if projectID == "" || projectID == got {
		return "", false
	}
	return fmt.Sprintf("Temporal Cloud reports project %q but spec.project is %q", got, projectID), true
}

// specMismatch reports whether the spec that Temporal Cloud reports differs
// from the desired spec, and describes how. Project is not compared.
func specMismatch(want, got tcloudv1alpha1.ConnectivityRuleSpec) (string, bool) {
	want.Project, got.Project = nil, nil
	if equality.Semantic.DeepEqual(want, got) {
		return "", false
	}
	return fmt.Sprintf("Temporal Cloud reports %s but the spec is %s", describe(got), describe(want)), true
}

// describe returns a short description of a rule's type and settings.
func describe(spec tcloudv1alpha1.ConnectivityRuleSpec) string {
	switch {
	case spec.Public != nil:
		return fmt.Sprintf("a public rule with enableStableIPs %t", spec.Public.EnableStableIPs)
	case spec.Private != nil:
		p := spec.Private
		out := fmt.Sprintf("a private rule in region %q", p.Region)
		if p.ConnectionID != "" {
			out += fmt.Sprintf(" with connectionID %q", p.ConnectionID)
		}
		if p.GCPProjectID != "" {
			out += fmt.Sprintf(" with gcpProjectID %q", p.GCPProjectID)
		}
		if p.AzurePEResourceID != "" {
			out += fmt.Sprintf(" with azurePEResourceID %q", p.AzurePEResourceID)
		}
		return out
	default:
		return "an empty rule"
	}
}
