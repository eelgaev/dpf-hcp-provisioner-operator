/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package dpuservicetemplate

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	dpuprovisioningv1alpha1 "github.com/nvidia/doca-platform/api/provisioning/v1alpha1"
)

func dpuCluster(namespace string, labels map[string]string) *dpuprovisioningv1alpha1.DPUCluster {
	return &dpuprovisioningv1alpha1.DPUCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cluster",
			Namespace: namespace,
			Labels:    labels,
		},
	}
}

func TestDPUClusterPredicate(t *testing.T) {
	tests := []struct {
		name  string
		event any
		want  bool
	}{
		{
			name: "create passes",
			event: event.CreateEvent{
				Object: dpuCluster("ns", nil),
			},
			want: true,
		},
		{
			name: "delete passes",
			event: event.DeleteEvent{
				Object: dpuCluster("ns", nil),
			},
			want: true,
		},
		{
			name: "label added passes",
			event: event.UpdateEvent{
				ObjectOld: dpuCluster("ns", nil),
				ObjectNew: dpuCluster("ns", map[string]string{"gap": "probe"}),
			},
			want: true,
		},
		{
			name: "label removed passes",
			event: event.UpdateEvent{
				ObjectOld: dpuCluster("ns", map[string]string{"gap": "probe"}),
				ObjectNew: dpuCluster("ns", nil),
			},
			want: true,
		},
		{
			name: "label value changed passes",
			event: event.UpdateEvent{
				ObjectOld: dpuCluster("ns", map[string]string{"gap": "old"}),
				ObjectNew: dpuCluster("ns", map[string]string{"gap": "new"}),
			},
			want: true,
		},
		{
			name: "status-only update is filtered",
			event: event.UpdateEvent{
				ObjectOld: dpuCluster("ns", map[string]string{"gap": "probe"}),
				ObjectNew: dpuCluster("ns", map[string]string{"gap": "probe"}),
			},
			want: false,
		},
	}
	p := dpuClusterPredicate()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got bool
			switch e := tt.event.(type) {
			case event.CreateEvent:
				got = p.Create(e)
			case event.UpdateEvent:
				got = p.Update(e)
			case event.DeleteEvent:
				got = p.Delete(e)
			case event.GenericEvent:
				got = p.Generic(e)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDPUClusterToNamespace(t *testing.T) {
	r := &DPUServiceTemplateReconciler{}
	got := r.dpuClusterToNamespace(context.Background(), dpuCluster("dpf-operator-system", nil))
	want := []reconcile.Request{
		{NamespacedName: types.NamespacedName{Name: "dpf-operator-system"}},
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Errorf("got %v, want %v", got, want)
	}
}
