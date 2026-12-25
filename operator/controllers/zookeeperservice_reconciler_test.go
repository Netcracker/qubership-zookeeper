package controllers

import (
	"context"
	"maps"
	"testing"

	zookeeperservice "github.com/Netcracker/qubership-zookeeper/operator/api/v1"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestServerDataClaim(t *testing.T) {
	tests := []struct {
		name      string
		crName    string
		claimName string
		want      bool
	}{
		{name: "server data claim", crName: "zookeeper", claimName: "pvc-zookeeper-1", want: true},
		{name: "multi digit id", crName: "zookeeper", claimName: "pvc-zookeeper-12", want: true},
		{name: "dotted cr name", crName: "zk.prod", claimName: "pvc-zk.prod-1", want: true},
		{name: "dot is not a wildcard", crName: "zk.prod", claimName: "pvc-zkXprod-1", want: false},
		{name: "snapshot claim", crName: "zookeeper", claimName: "pvc-zookeeper-snapshots", want: false},
		{name: "other cr", crName: "zookeeper", claimName: "pvc-other-1", want: false},
		{name: "extra suffix", crName: "zookeeper", claimName: "pvc-zookeeper-1-extra", want: false},
		{name: "missing id", crName: "zookeeper", claimName: "pvc-zookeeper-", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := serverDataClaim(tt.crName, tt.claimName)
			if err != nil {
				t.Fatalf("serverDataClaim() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("serverDataClaim() = %v, want %v", got, tt.want)
			}
		})
	}
}

func newClaim(name, size string, annotations map[string]string) *corev1.PersistentVolumeClaim {
	claim := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "zookeeper", Annotations: annotations},
	}
	if size != "" {
		claim.Spec.Resources.Requests = corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(size)}
	}
	return claim
}

func TestUpdatePersistentVolumeClaimResizedClaim(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	cr := &zookeeperservice.ZooKeeperService{ObjectMeta: metav1.ObjectMeta{Name: "zookeeper", Namespace: "zookeeper"}}
	marked := map[string]string{pvcChangedByJobAnnotation: "resizer-job", "keep": "me"}

	tests := []struct {
		name            string
		storedSize      string
		annotations     map[string]string
		desiredSize     string
		predefined      bool
		wantErr         bool
		wantUpdated     bool
		wantAnnotations map[string]string
		wantSize        string
	}{
		{
			name: "matching size removes only the resizer annotation", storedSize: "1Gi", annotations: marked, desiredSize: "1Gi",
			wantUpdated: true, wantAnnotations: map[string]string{"keep": "me"}, wantSize: "1Gi",
		},
		{
			name: "annotation is the only one", storedSize: "1Gi", annotations: map[string]string{pvcChangedByJobAnnotation: "resizer-job"}, desiredSize: "1Gi",
			wantUpdated: true, wantAnnotations: map[string]string{}, wantSize: "1Gi",
		},
		{
			// The operator does not compare sizes; the existing grow logic applies the larger request.
			name: "larger desired size removes the annotation and grows the claim", storedSize: "1Gi", annotations: marked, desiredSize: "2Gi",
			wantUpdated: true, wantAnnotations: map[string]string{"keep": "me"}, wantSize: "2Gi",
		},
		{
			// The resizer grew the claim above the custom resource size: the existing shrink check rejects it.
			name: "smaller desired size fails and keeps the annotation", storedSize: "5Gi", annotations: marked, desiredSize: "2Gi",
			wantErr: true, wantAnnotations: marked, wantSize: "5Gi",
		},
		{
			name: "predefined claim copy removes the annotation", storedSize: "1Gi", annotations: marked, predefined: true,
			wantUpdated: true, wantAnnotations: map[string]string{"keep": "me"}, wantSize: "1Gi",
		},
		{
			name: "claim without the annotation and without changes is not updated", storedSize: "1Gi", annotations: map[string]string{"keep": "me"}, desiredSize: "1Gi",
			wantAnnotations: map[string]string{"keep": "me"}, wantSize: "1Gi",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stored := newClaim("pvc-zookeeper-1", tt.storedSize, maps.Clone(tt.annotations))
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(stored).Build()
			r := &ZooKeeperServiceReconciler{Client: c, Scheme: scheme}

			key := types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}
			found := &corev1.PersistentVolumeClaim{}
			if err := c.Get(context.TODO(), key, found); err != nil {
				t.Fatal(err)
			}
			resourceVersion := found.ResourceVersion
			desired := newClaim(stored.Name, tt.desiredSize, nil)
			if tt.predefined {
				// predefined_claim passes a separately fetched copy of the same claim as the desired object.
				desired = &corev1.PersistentVolumeClaim{}
				if err := c.Get(context.TODO(), key, desired); err != nil {
					t.Fatal(err)
				}
			}
			err := r.updatePersistentVolumeClaim(found, desired, cr, logr.Discard())
			if (err != nil) != tt.wantErr {
				t.Fatalf("updatePersistentVolumeClaim() error = %v, wantErr %v", err, tt.wantErr)
			}

			result := &corev1.PersistentVolumeClaim{}
			if err := c.Get(context.TODO(), key, result); err != nil {
				t.Fatal(err)
			}
			if updated := result.ResourceVersion != resourceVersion; updated != tt.wantUpdated {
				t.Fatalf("claim updated = %v, want %v", updated, tt.wantUpdated)
			}
			if !maps.Equal(result.Annotations, tt.wantAnnotations) {
				t.Fatalf("annotations = %v, want %v", result.Annotations, tt.wantAnnotations)
			}
			got := result.Spec.Resources.Requests[corev1.ResourceStorage]
			if got.Cmp(resource.MustParse(tt.wantSize)) != 0 {
				t.Fatalf("storage request = %s, want %s", got.String(), tt.wantSize)
			}
		})
	}
}
