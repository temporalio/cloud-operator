package v1alpha1_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	cloudcommon "github.com/temporalio/cloud-operator/api/cloud/common"
	tcloudv1alpha1 "github.com/temporalio/cloud-operator/api/cloud/v1alpha1"
	tcloudconnectivityrulev1 "go.temporal.io/cloud-sdk/api/connectivityrule/v1"
	tcloudresourcev1 "go.temporal.io/cloud-sdk/api/resource/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const azurePEResourceID = "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Network/privateEndpoints/pe"

func publicRuleProto(stableIPs bool) *tcloudconnectivityrulev1.ConnectivityRuleSpec {
	return &tcloudconnectivityrulev1.ConnectivityRuleSpec{
		ConnectionType: &tcloudconnectivityrulev1.ConnectivityRuleSpec_PublicRule{
			PublicRule: &tcloudconnectivityrulev1.PublicConnectivityRule{EnableStableIps: stableIPs},
		},
	}
}

func privateRuleProto(
	r *tcloudconnectivityrulev1.PrivateConnectivityRule,
) *tcloudconnectivityrulev1.ConnectivityRuleSpec {
	return &tcloudconnectivityrulev1.ConnectivityRuleSpec{
		ConnectionType: &tcloudconnectivityrulev1.ConnectivityRuleSpec_PrivateRule{PrivateRule: r},
	}
}

func TestConnectivityRuleSpec_FromProto(t *testing.T) {
	cases := []struct {
		name    string
		in      *tcloudconnectivityrulev1.ConnectivityRuleSpec
		expSpec tcloudv1alpha1.ConnectivityRuleSpec
	}{
		{
			name:    "nil spec yields an empty spec",
			in:      nil,
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{},
		},
		{
			name: "public rule yields public",
			in:   publicRuleProto(true),
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{
				Public: &tcloudv1alpha1.PublicConnectivityRule{EnableStableIPs: true},
			},
		},
		{
			name: "public rule without stable IPs yields an empty public",
			in:   publicRuleProto(false),
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{
				Public: &tcloudv1alpha1.PublicConnectivityRule{},
			},
		},
		{
			name: "AWS private rule yields its region and connection ID",
			in: privateRuleProto(&tcloudconnectivityrulev1.PrivateConnectivityRule{
				Region:       "aws-us-west-2",
				ConnectionId: "vpce-0123456789abcdef0",
			}),
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:       "aws-us-west-2",
					ConnectionID: "vpce-0123456789abcdef0",
				},
			},
		},
		{
			name: "GCP private rule yields its GCP project ID",
			in: privateRuleProto(&tcloudconnectivityrulev1.PrivateConnectivityRule{
				Region:       "gcp-us-central1",
				ConnectionId: "1234567890",
				GcpProjectId: "my-project",
			}),
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:       "gcp-us-central1",
					ConnectionID: "1234567890",
					GCPProjectID: "my-project",
				},
			},
		},
		{
			name: "Azure private rule yields no connection ID",
			in: privateRuleProto(&tcloudconnectivityrulev1.PrivateConnectivityRule{
				Region:            "azure-eastus",
				ConnectionId:      "link-id-from-cloud",
				AzurePeResourceId: azurePEResourceID,
			}),
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:            "azure-eastus",
					AzurePEResourceID: azurePEResourceID,
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			var s tcloudv1alpha1.ConnectivityRuleSpec
			got := s.FromProto(tc.in)
			require.Equal(tc.expSpec, got)
		})
	}
}

func TestConnectivityRuleSpec_ToProto(t *testing.T) {
	cases := []struct {
		name     string
		spec     tcloudv1alpha1.ConnectivityRuleSpec
		expProto *tcloudconnectivityrulev1.ConnectivityRuleSpec
	}{
		{
			name:     "empty spec yields no connection type",
			spec:     tcloudv1alpha1.ConnectivityRuleSpec{},
			expProto: &tcloudconnectivityrulev1.ConnectivityRuleSpec{},
		},
		{
			name: "public yields a public rule",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Public: &tcloudv1alpha1.PublicConnectivityRule{EnableStableIPs: true},
			},
			expProto: publicRuleProto(true),
		},
		{
			name: "project yields nothing in the proto spec",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Project: &cloudcommon.ResourceReferenceOrID{ID: "proj-1"},
				Public:  &tcloudv1alpha1.PublicConnectivityRule{},
			},
			expProto: publicRuleProto(false),
		},
		{
			name: "GCP private yields a private rule with its GCP project ID",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:       "gcp-us-central1",
					ConnectionID: "1234567890",
					GCPProjectID: "my-project",
				},
			},
			expProto: privateRuleProto(&tcloudconnectivityrulev1.PrivateConnectivityRule{
				Region:       "gcp-us-central1",
				ConnectionId: "1234567890",
				GcpProjectId: "my-project",
			}),
		},
		{
			name: "Azure private yields a private rule with its Private Endpoint ID",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:            "azure-eastus",
					AzurePEResourceID: azurePEResourceID,
				},
			},
			expProto: privateRuleProto(&tcloudconnectivityrulev1.PrivateConnectivityRule{
				Region:            "azure-eastus",
				AzurePeResourceId: azurePEResourceID,
			}),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			got := tc.spec.ToProto()
			require.True(proto.Equal(tc.expProto, got), "expected %v, got %v", tc.expProto, got)
		})
	}
}

func TestConnectivityRuleSpec_RoundTrip(t *testing.T) {
	cases := []struct {
		name string
		spec tcloudv1alpha1.ConnectivityRuleSpec
	}{
		{
			name: "public yields the same spec",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Public: &tcloudv1alpha1.PublicConnectivityRule{EnableStableIPs: true},
			},
		},
		{
			name: "AWS private yields the same spec",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:       "aws-us-east-1",
					ConnectionID: "vpce-0123456789abcdef0",
				},
			},
		},
		{
			name: "GCP private yields the same spec",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:       "gcp-europe-west1",
					ConnectionID: "42",
					GCPProjectID: "my-project",
				},
			},
		},
		{
			name: "Azure private yields the same spec",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:            "azure-westeurope",
					AzurePEResourceID: azurePEResourceID,
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			var s tcloudv1alpha1.ConnectivityRuleSpec
			got := s.FromProto(tc.spec.ToProto())
			require.Equal(tc.spec, got)
		})
	}
}

func TestConnectivityRule_FromProto(t *testing.T) {
	created := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	newCR := func() tcloudv1alpha1.ConnectivityRule {
		cr := tcloudv1alpha1.ConnectivityRule{}
		cr.Name = "prod-vpce"
		cr.Namespace = "apps"
		cr.Spec.Project = &cloudcommon.ResourceReferenceOrID{
			Ref: &cloudcommon.ResourceReference{Name: "prod"},
		}
		return cr
	}
	expProject := &cloudcommon.ResourceReferenceOrID{
		Ref: &cloudcommon.ResourceReference{Name: "prod"},
	}

	cases := []struct {
		name      string
		in        *tcloudconnectivityrulev1.ConnectivityRule
		expSpec   tcloudv1alpha1.ConnectivityRuleSpec
		expStatus tcloudv1alpha1.ConnectivityRuleStatus
	}{
		{
			name:    "nil proto yields only the CR's project",
			in:      nil,
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{Project: expProject},
		},
		{
			name: "private rule yields its spec, status and project reference",
			in: &tcloudconnectivityrulev1.ConnectivityRule{
				Id:               "rule-1",
				ResourceVersion:  "rv-1",
				State:            tcloudresourcev1.ResourceState_RESOURCE_STATE_ACTIVE,
				AsyncOperationId: "op-1",
				CreatedTime:      timestamppb.New(created),
				ProjectId:        "proj-1",
				Spec: privateRuleProto(&tcloudconnectivityrulev1.PrivateConnectivityRule{
					Region:       "aws-us-west-2",
					ConnectionId: "vpce-0123456789abcdef0",
				}),
			},
			expSpec: tcloudv1alpha1.ConnectivityRuleSpec{
				Project: expProject,
				Private: &tcloudv1alpha1.PrivateConnectivityRule{
					Region:       "aws-us-west-2",
					ConnectionID: "vpce-0123456789abcdef0",
				},
			},
			expStatus: tcloudv1alpha1.ConnectivityRuleStatus{
				Resource: cloudcommon.ResourceStatus{
					ID:               "rule-1",
					Version:          "rv-1",
					State:            cloudcommon.ResourceStateActive,
					AsyncOperationID: "op-1",
					CreatedTime:      &metav1.Time{Time: created},
				},
				References: tcloudv1alpha1.ConnectivityRuleReferences{Project: "proj-1"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			cr := newCR()
			got := cr.FromProto(tc.in)
			require.Equal(cr.ObjectMeta, got.ObjectMeta)
			require.Equal(tc.expSpec, got.Spec)
			require.Equal(tc.expStatus, got.Status)
			require.NotSame(cr.Spec.Project, got.Spec.Project)
		})
	}
}

func TestConnectivityRule_ToProto(t *testing.T) {
	cases := []struct {
		name     string
		spec     tcloudv1alpha1.ConnectivityRuleSpec
		status   tcloudv1alpha1.ConnectivityRuleStatus
		expProto *tcloudconnectivityrulev1.ConnectivityRule
	}{
		{
			name: "resolved project reference yields the project ID",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Project: &cloudcommon.ResourceReferenceOrID{
					Ref: &cloudcommon.ResourceReference{Name: "prod"},
				},
				Public: &tcloudv1alpha1.PublicConnectivityRule{EnableStableIPs: true},
			},
			status: tcloudv1alpha1.ConnectivityRuleStatus{
				Resource:   cloudcommon.ResourceStatus{ID: "rule-1"},
				References: tcloudv1alpha1.ConnectivityRuleReferences{Project: "proj-1"},
			},
			expProto: &tcloudconnectivityrulev1.ConnectivityRule{
				Spec:      publicRuleProto(true),
				ProjectId: "proj-1",
			},
		},
		{
			name: "no project yields no project ID",
			spec: tcloudv1alpha1.ConnectivityRuleSpec{
				Public: &tcloudv1alpha1.PublicConnectivityRule{},
			},
			expProto: &tcloudconnectivityrulev1.ConnectivityRule{
				Spec: publicRuleProto(false),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(tt *testing.T) {
			require := require.New(tt)
			cr := tcloudv1alpha1.ConnectivityRule{Spec: tc.spec, Status: tc.status}
			got := cr.ToProto()
			require.True(proto.Equal(tc.expProto, got), "expected %v, got %v", tc.expProto, got)
		})
	}
}
