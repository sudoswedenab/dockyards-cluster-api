// Copyright 2025 Sudo Sweden AB
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mockcrds

import (
	controlplanev1 "github.com/siderolabs/cluster-api-control-plane-provider-talos/api/v1alpha3"
	dockyardsv1 "github.com/sudoswedenab/dockyards-backend/api/v1alpha3"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
)

var (
	DockyardsNode         = mockCRD(dockyardsv1.NodeKind, "nodes", dockyardsv1.GroupVersion, apiextensionsv1.NamespaceScoped)
	DockyardsCluster      = mockCRD(dockyardsv1.ClusterKind, "clusters", dockyardsv1.GroupVersion, apiextensionsv1.NamespaceScoped)
	DockyardsWorkload     = mockCRD(dockyardsv1.WorkloadKind, "workloads", dockyardsv1.GroupVersion, apiextensionsv1.NamespaceScoped)
	ClusterAPIMachine     = mockCRD("Machine", "machines", clusterv1.GroupVersion, apiextensionsv1.NamespaceScoped)
	ClusterAPICluster     = mockCRD("Cluster", "clusters", clusterv1.GroupVersion, apiextensionsv1.NamespaceScoped)
	TalosControlPlane     = mockCRD("TalosControlPlane", "taloscontrolplanes", controlplanev1.GroupVersion, apiextensionsv1.NamespaceScoped)
	DockyardsOrganization = mockCRD(dockyardsv1.OrganizationKind, "organizations", dockyardsv1.GroupVersion, apiextensionsv1.ClusterScoped)
	DockyardsNodePool     = mockCRD(dockyardsv1.NodePoolKind, "nodepools", dockyardsv1.GroupVersion, apiextensionsv1.NamespaceScoped)

	CRDs = []*apiextensionsv1.CustomResourceDefinition{
		DockyardsNode,
		DockyardsCluster,
		DockyardsWorkload,
		ClusterAPIMachine,
		ClusterAPICluster,
		TalosControlPlane,
		DockyardsOrganization,
		DockyardsNodePool,
	}
)

func mockCRD(kind, plural string, groupVersion schema.GroupVersion, scope apiextensionsv1.ResourceScope) *apiextensionsv1.CustomResourceDefinition {
	const objectType = "object"

	return &apiextensionsv1.CustomResourceDefinition{
		TypeMeta: metav1.TypeMeta{
			APIVersion: apiextensionsv1.SchemeGroupVersion.String(),
			Kind:       "CustomResourceDefinition",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: plural + "." + groupVersion.Group,
		},
		Spec: apiextensionsv1.CustomResourceDefinitionSpec{
			Group: groupVersion.Group,
			Scope: scope,
			Names: apiextensionsv1.CustomResourceDefinitionNames{
				Plural: plural,
				Kind:   kind,
			},
			Versions: []apiextensionsv1.CustomResourceDefinitionVersion{
				{
					Name:    groupVersion.Version,
					Served:  true,
					Storage: true,
					Subresources: &apiextensionsv1.CustomResourceSubresources{
						Status: &apiextensionsv1.CustomResourceSubresourceStatus{},
					},
					Schema: &apiextensionsv1.CustomResourceValidation{
						OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
							Type: objectType,
							Properties: map[string]apiextensionsv1.JSONSchemaProps{
								"spec": {
									Type:                   objectType,
									XPreserveUnknownFields: new(true),
								},
								"status": {
									Type:                   objectType,
									XPreserveUnknownFields: new(true),
								},
							},
						},
					},
				},
			},
		},
	}
}
