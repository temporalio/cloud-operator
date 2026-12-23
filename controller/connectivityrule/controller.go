package connectivityrule

import (
	"log/slog"

	"github.com/temporalio/kube-temporal/pkg/controller"
	"github.com/temporalio/kube-temporal/pkg/controller/config"

	"github.com/temporalio/cloud-operator/pkg/reconciler/base"
)

// +kubebuilder:rbac:groups=cloud.temporal.io,resources=connectivityrules,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=cloud.temporal.io,resources=connectivityrules/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=cloud.temporal.io,resources=connectivityrules/finalizers,verbs=update

const (
	ControllerName = "connectivityrule"

	// resourceKind names the Temporal Cloud resource in messages.
	resourceKind = "connectivity rule"
)

// New returns a new [controller.Controller] that handles
// [tcloudv1alpha1.ConnectivityRule] resources.
func New(
	cfg config.Config,
	logger *slog.Logger,
	opts ...base.NewOption,
) *controller.Controller {
	return controller.New(
		ControllerName,
		cfg,
		NewReconciler(opts...),
		controller.WithLogger(logger),
	)
}
