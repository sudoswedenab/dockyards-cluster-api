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

package controllers_test

import (
	"testing"

	"github.com/onsi/gomega"
	dockyardsv1 "github.com/sudoswedenab/dockyards-backend/api/v1alpha3"
	"github.com/sudoswedenab/dockyards-cluster-api/controllers"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/envtest/komega"
)

func TestMachineReconcile_Reconcile(t *testing.T) {
	c := mgr.GetClient()

	t.Run("test machine addresses", func(t *testing.T) {
		ctx := t.Context()
		g := gomega.NewWithT(t)

		namespace := corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "test-",
			},
		}

		g.Expect(c.Create(ctx, &namespace)).To(gomega.Succeed())
		g.Eventually(komega.Get(&namespace)).Should(gomega.Succeed())

		dockyardsOrganization := dockyardsv1.Organization{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "test-",
			},
		}

		g.Expect(c.Create(ctx, &dockyardsOrganization)).To(gomega.Succeed())
		g.Eventually(komega.Get(&dockyardsOrganization)).Should(gomega.Succeed())

		dockyardsCluster := dockyardsv1.Cluster{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:    namespace.Name,
				GenerateName: "test-",
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: dockyardsv1.GroupVersion.String(),
						Kind:       dockyardsv1.OrganizationKind,
						Name:       dockyardsOrganization.Name,
						UID:        dockyardsOrganization.UID,
					},
				},
			},
		}

		g.Expect(c.Create(ctx, &dockyardsCluster)).To(gomega.Succeed())
		g.Eventually(komega.Get(&dockyardsCluster)).Should(gomega.Succeed())

		dockyardsNodePool := dockyardsv1.NodePool{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:    namespace.Name,
				GenerateName: "test-",
			},
		}

		g.Expect(c.Create(ctx, &dockyardsNodePool)).To(gomega.Succeed())
		g.Eventually(komega.Get(&dockyardsNodePool)).Should(gomega.Succeed())

		machine := clusterv1.Machine{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:    namespace.Name,
				GenerateName: "test-",
				Labels: map[string]string{
					clusterv1.MachineDeploymentNameLabel: dockyardsNodePool.Name,
				},
			},
			Spec: clusterv1.MachineSpec{
				ClusterName: dockyardsCluster.Name,
				InfrastructureRef: clusterv1.ContractVersionedObjectReference{
					Name: "test-1",
				},
			},
		}

		g.Expect(c.Create(ctx, &machine)).To(gomega.Succeed())
		g.Eventually(komega.Get(&machine)).To(gomega.Succeed())
		g.Eventually(komega.UpdateStatus(&machine, func() {
			machine.Status.Addresses = clusterv1.MachineAddresses{
				{
					Type:    clusterv1.MachineExternalDNS,
					Address: "dockyards.dev",
				},
				{
					Type:    clusterv1.MachineExternalIP,
					Address: "203.0.113.123",
				},
				{
					Type:    clusterv1.MachineExternalIP,
					Address: "2001:db8::123",
				},
				{
					Type:    clusterv1.MachineHostName,
					Address: "test-1",
				},
				{
					Type:    clusterv1.MachineInternalIP,
					Address: "192.168.0.10",
				},
				{
					Type:    clusterv1.MachineInternalIP,
					Address: "2001:db8::10",
				},
			}
		})).Should(gomega.Succeed())

		dockyardsNode := dockyardsv1.Node{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: machine.Namespace,
				Name:      machine.Spec.InfrastructureRef.Name,
			},
		}

		g.Expect(c.Create(ctx, &dockyardsNode)).To(gomega.Succeed())
		g.Eventually(komega.Get(&dockyardsNode)).Should(gomega.Succeed())

		r := controllers.MachineReconciler{
			Client: c,
		}

		req := ctrl.Request{
			NamespacedName: types.NamespacedName{
				Namespace: machine.Namespace,
				Name:      machine.Name,
			},
		}

		result, err := r.Reconcile(ctx, req)
		g.Expect(result).To(gomega.BeZero())
		g.Expect(err).ToNot(gomega.HaveOccurred())

		g.Eventually(func(g gomega.Gomega) {
			addresses := []string{
				"192.168.0.10",
				"2001:db8::10",
			}

			g.Eventually(komega.Get(&dockyardsNode)).Should(gomega.Succeed())
			g.Expect(dockyardsNode.Status.Addresses).To(gomega.Equal(addresses))
		}).Should(gomega.Succeed())
	})
}
