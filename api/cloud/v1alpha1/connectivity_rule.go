package v1alpha1

import (
	"strings"

	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tmprlcorev1 "github.com/temporalio/kube-temporal/api/core/v1"
	"github.com/temporalio/kube-temporal/pkg/kube/transform"
	tcloudconnectivityrulev1 "go.temporal.io/cloud-sdk/api/connectivityrule/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// connectivityRuleRegionPrefixAzure starts the name of every Azure region.
const connectivityRuleRegionPrefixAzure = "azure-"

// ConnectivityRule represents an instance of a Temporal Cloud Connectivity
// Rule. A Connectivity Rule controls whether clients reach the Namespaces it
// is applied to over the public internet or only from a private network.
//
// Temporal Cloud gives a Connectivity Rule no name, so the CR's metadata.name
// is local to Kubernetes and is not sent to Temporal Cloud.
// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="ID",type=string,JSONPath=`.status.resource.id`
// +kubebuilder:printcolumn:name="Region",type=string,JSONPath=`.spec.private.region`
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.resource.state`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type ConnectivityRule struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec defines the desired state of the Connectivity Rule. It cannot be
	// changed after creation, because Temporal Cloud cannot update a
	// Connectivity Rule.
	// A CR that adopts an existing Connectivity Rule can leave it out, and
	// adopting fills it in from Temporal Cloud.
	// +optional
	Spec ConnectivityRuleSpec `json:"spec,omitzero"`
	// Status describes the current status of the Connectivity Rule.
	// +optional
	Status ConnectivityRuleStatus `json:"status,omitempty"`
}

// ConnectivityRuleSpec describes the desired state of a Temporal Cloud
// Connectivity Rule.
//
// Ref: https://github.com/temporalio/cloud-api/blob/main/temporal/api/cloud/connectivityrule/v1/message.proto
// +k8s:openapi-gen=true
// +kubebuilder:validation:XValidation:rule="has(self.public) != has(self.private)",message="exactly one of public or private must be set"
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec cannot be changed after creation, because Temporal Cloud cannot update a Connectivity Rule. Create a new ConnectivityRule instead"
type ConnectivityRuleSpec struct {
	// Project is the Project the Connectivity Rule belongs to. It contains
	// *either* a Temporal Cloud Project identifier string *or* a reference to
	// a cloud.temporal.io/Project. If it is not set, the Connectivity Rule is
	// created in the account's default Project.
	// Maps to Temporal Cloud proto `CreateConnectivityRuleRequest.project_id`.
	// +optional
	Project *cloudcommon.ResourceReferenceOrID `json:"project,omitempty"`
	// Public makes this a rule that allows access to Namespaces over the
	// public internet.
	// Maps to Temporal Cloud proto `ConnectivityRuleSpec.public_rule`.
	// +optional
	Public *PublicConnectivityRule `json:"public,omitempty"`
	// Private makes this a rule that allows access to Namespaces only from a
	// specific private network endpoint.
	// Maps to Temporal Cloud proto `ConnectivityRuleSpec.private_rule`.
	// +optional
	Private *PrivateConnectivityRule `json:"private,omitempty"`
}

// PublicConnectivityRule allows access to Namespaces over the public internet.
// Maps to Temporal Cloud proto `PublicConnectivityRule`.
type PublicConnectivityRule struct {
	// EnableStableIPs connects Namespaces through a predictable set of IP
	// addresses on the public internet.
	// Maps to Temporal Cloud proto `PublicConnectivityRule.enable_stable_ips`.
	// +optional
	EnableStableIPs bool `json:"enableStableIPs,omitempty"`
}

// PrivateConnectivityRule allows access to Namespaces only from a specific
// private network endpoint. Which fields are required depends on the cloud
// that the region is in.
//
//   - AWS needs connectionID.
//   - GCP needs connectionID and gcpProjectID.
//   - Azure needs azurePEResourceID. Temporal Cloud sets connectionID itself,
//     so the CR must leave it out.
//
// Maps to Temporal Cloud proto `PrivateConnectivityRule`.
// +kubebuilder:validation:XValidation:rule="!self.region.startsWith('aws-') || (has(self.connectionID) && self.connectionID.matches('^vpce-[0-9a-f]+$'))",message="connectionID must be a VPC endpoint ID such as vpce-0123456789abcdef0 for an AWS region",fieldPath=".connectionID"
// +kubebuilder:validation:XValidation:rule="!self.region.startsWith('gcp-') || (has(self.connectionID) && self.connectionID.matches('^[0-9]+$'))",message="connectionID must be a numeric Private Service Connect connection ID for a GCP region",fieldPath=".connectionID"
// +kubebuilder:validation:XValidation:rule="!self.region.startsWith('gcp-') || has(self.gcpProjectID)",message="gcpProjectID is required for a GCP region",fieldPath=".gcpProjectID"
// +kubebuilder:validation:XValidation:rule="!has(self.gcpProjectID) || self.region.startsWith('gcp-')",message="gcpProjectID can only be set for a GCP region",fieldPath=".gcpProjectID"
// +kubebuilder:validation:XValidation:rule="!self.region.startsWith('azure-') || has(self.azurePEResourceID)",message="azurePEResourceID is required for an Azure region",fieldPath=".azurePEResourceID"
// +kubebuilder:validation:XValidation:rule="!self.region.startsWith('azure-') || !has(self.connectionID)",message="connectionID cannot be set for an Azure region, because Temporal Cloud sets it",fieldPath=".connectionID"
// +kubebuilder:validation:XValidation:rule="!has(self.azurePEResourceID) || self.region.startsWith('azure-')",message="azurePEResourceID can only be set for an Azure region",fieldPath=".azurePEResourceID"
type PrivateConnectivityRule struct {
	// Region is the Temporal Cloud region of the Connectivity Rule, such as
	// aws-us-west-2, gcp-us-central1 or azure-eastus. It should be the region
	// of the Namespaces the rule is applied to.
	// Maps to Temporal Cloud proto `PrivateConnectivityRule.region`.
	// +required
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^(aws|gcp|azure)-[a-z0-9-]+$`
	Region string `json:"region"`
	// ConnectionID identifies the private endpoint that clients connect from.
	// For AWS it is the VPC endpoint ID, such as vpce-0123456789abcdef0. For
	// GCP it is the numeric Private Service Connect connection ID. For Azure
	// it must be left out.
	// Maps to Temporal Cloud proto `PrivateConnectivityRule.connection_id`.
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	ConnectionID string `json:"connectionID,omitempty"`
	// GCPProjectID is the ID of the GCP project that the Private Service
	// Connect endpoint is in. Required for a GCP region, and only allowed for
	// one.
	// Maps to Temporal Cloud proto `PrivateConnectivityRule.gcp_project_id`.
	// +optional
	// +kubebuilder:validation:Pattern=`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`
	GCPProjectID string `json:"gcpProjectID,omitempty"`
	// AzurePEResourceID is the Azure Resource Manager ID of the Azure Private
	// Endpoint, such as
	// /subscriptions/{subscription}/resourceGroups/{group}/providers/Microsoft.Network/privateEndpoints/{name}.
	// Required for an Azure region, and only allowed for one.
	// Maps to Temporal Cloud proto `PrivateConnectivityRule.azure_pe_resource_id`.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	// +kubebuilder:validation:XValidation:rule="self.matches('(?i)^/subscriptions/[^/]+/resourceGroups/[^/]+/providers/Microsoft\\\\.Network/privateEndpoints/[^/]+$')",message="azurePEResourceID must be an Azure Private Endpoint resource ID such as /subscriptions/{subscription}/resourceGroups/{group}/providers/Microsoft.Network/privateEndpoints/{name}"
	AzurePEResourceID string `json:"azurePEResourceID,omitempty"`
}

// ConnectivityRuleStatus describes the current status of a Temporal Cloud
// Connectivity Rule.
// +k8s:openapi-gen=true
type ConnectivityRuleStatus struct {
	tmprlcorev1.StatusBase `json:",inline"`
	// Resource contains common information about the Temporal Cloud resource
	// that this CR represents. Temporal Cloud does not report a last modified
	// time for Connectivity Rules, so lastModifiedTime is never set.
	// +optional
	Resource cloudcommon.ResourceStatus `json:"resource,omitzero"`
	// References contains the Temporal Cloud IDs of related resources.
	// +optional
	References ConnectivityRuleReferences `json:"references,omitzero"`
}

// ConnectivityRuleReferences contains the Temporal Cloud IDs of resources
// related to a Connectivity Rule.
type ConnectivityRuleReferences struct {
	// Project is the Temporal Cloud ID of the Project that contains the
	// Connectivity Rule.
	// Maps to Temporal Cloud proto `ConnectivityRule.project_id`.
	// +optional
	Project string `json:"project,omitempty"`
}

// ConnectivityRuleList is a list of ConnectivityRule resources.
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type ConnectivityRuleList struct {
	metav1.TypeMeta `json:",inline"`
	// Standard list metadata.
	// +optional
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []ConnectivityRule `json:"items"`
}

// FromProto returns a ConnectivityRule from the supplied Temporal Cloud
// ConnectivityRule proto message. Object metadata and Spec.Project are kept
// from the receiver. The Project ID that Temporal Cloud reports goes in
// Status.References.Project.
func (r ConnectivityRule) FromProto(
	in *tcloudconnectivityrulev1.ConnectivityRule,
) *ConnectivityRule {
	out := ConnectivityRule{
		TypeMeta:   r.TypeMeta,
		ObjectMeta: r.ObjectMeta,
	}
	out.Spec.Project = r.Spec.Project.DeepCopy()

	if in == nil {
		return &out
	}

	var spec ConnectivityRuleSpec
	out.Spec = spec.FromProto(in.GetSpec())
	out.Spec.Project = r.Spec.Project.DeepCopy()

	out.Status.Resource.ID = in.GetId()
	out.Status.Resource.Version = in.GetResourceVersion()
	out.Status.Resource.State.FromProto(in.GetState())
	out.Status.Resource.AsyncOperationID = in.GetAsyncOperationId()
	out.Status.Resource.CreatedTime = transform.TimeFromProto(in.GetCreatedTime())

	out.Status.References.Project = in.GetProjectId()
	return &out
}

// ToProto returns the Temporal Cloud ConnectivityRule that represents the
// CR. It sets only the spec and the Project ID, which comes from
// Status.References.Project.
func (r ConnectivityRule) ToProto() *tcloudconnectivityrulev1.ConnectivityRule {
	return &tcloudconnectivityrulev1.ConnectivityRule{
		Spec:      r.Spec.ToProto(),
		ProjectId: r.Status.References.Project,
	}
}

// FromProto returns a ConnectivityRuleSpec from the supplied Temporal Cloud
// ConnectivityRuleSpec proto message. Project is not part of the proto spec,
// so it is left unset.
//
// Temporal Cloud sets connection_id on an Azure rule, and the CR rejects it
// for Azure, so it is dropped.
func (s ConnectivityRuleSpec) FromProto(
	in *tcloudconnectivityrulev1.ConnectivityRuleSpec,
) ConnectivityRuleSpec {
	out := ConnectivityRuleSpec{}
	switch {
	case in.GetPublicRule() != nil:
		out.Public = &PublicConnectivityRule{
			EnableStableIPs: in.GetPublicRule().GetEnableStableIps(),
		}
	case in.GetPrivateRule() != nil:
		pr := in.GetPrivateRule()
		out.Private = &PrivateConnectivityRule{
			Region:            pr.GetRegion(),
			ConnectionID:      pr.GetConnectionId(),
			GCPProjectID:      pr.GetGcpProjectId(),
			AzurePEResourceID: pr.GetAzurePeResourceId(),
		}
		if out.Private.IsAzure() {
			out.Private.ConnectionID = ""
		}
	}
	return out
}

// ToProto returns the Temporal Cloud ConnectivityRuleSpec for the spec.
// Project is not part of the proto spec, so it is not sent here.
func (s ConnectivityRuleSpec) ToProto() *tcloudconnectivityrulev1.ConnectivityRuleSpec {
	out := &tcloudconnectivityrulev1.ConnectivityRuleSpec{}
	switch {
	case s.Public != nil:
		out.ConnectionType = &tcloudconnectivityrulev1.ConnectivityRuleSpec_PublicRule{
			PublicRule: &tcloudconnectivityrulev1.PublicConnectivityRule{
				EnableStableIps: s.Public.EnableStableIPs,
			},
		}
	case s.Private != nil:
		out.ConnectionType = &tcloudconnectivityrulev1.ConnectivityRuleSpec_PrivateRule{
			PrivateRule: &tcloudconnectivityrulev1.PrivateConnectivityRule{
				Region:            s.Private.Region,
				ConnectionId:      s.Private.ConnectionID,
				GcpProjectId:      s.Private.GCPProjectID,
				AzurePeResourceId: s.Private.AzurePEResourceID,
			},
		}
	}
	return out
}

// IsAzure reports whether the rule is in an Azure region.
func (r PrivateConnectivityRule) IsAzure() bool {
	return strings.HasPrefix(r.Region, connectivityRuleRegionPrefixAzure)
}
