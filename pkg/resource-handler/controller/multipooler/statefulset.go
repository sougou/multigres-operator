package multipooler

import (
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"

	multigresv1alpha1 "github.com/numtide/multigres-operator/api/v1alpha1"
	"github.com/numtide/multigres-operator/pkg/resource-handler/controller/metadata"
	"github.com/numtide/multigres-operator/pkg/resource-handler/controller/storage"
)

const (
	// ComponentName is the component label value for multipooler resources
	ComponentName = "multipooler"

	// DefaultReplicas is the default number of multipooler replicas
	DefaultReplicas int32 = 1

	// Default container images
	DefaultMultiPoolerImage = "ghcr.io/numtide/multipooler:latest"
	DefaultPgctldImage      = "ghcr.io/numtide/pgctld:latest"
	DefaultPostgresImage    = "postgres:16"

	// DefaultStorageSize is the default storage size for postgres data
	DefaultStorageSize = "10Gi"

	// DataVolumeName is the name of the data volume
	DataVolumeName = "data"

	// DataMountPath is the mount path for postgres data
	DataMountPath = "/var/lib/postgresql"
)

// BuildStatefulSet creates a StatefulSet for the MultiPooler.
// Returns a deterministic StatefulSet based on the MultiPooler spec.
func BuildStatefulSet(
	mp *multigresv1alpha1.MultiPooler,
	scheme *runtime.Scheme,
) (*appsv1.StatefulSet, error) {
	replicas := DefaultReplicas
	if mp.Spec.Replicas != nil {
		replicas = *mp.Spec.Replicas
	}

	headlessServiceName := mp.Name + "-headless"
	labels := metadata.BuildStandardLabels(mp.Name, ComponentName, mp.Spec.CellName)
	podLabels := metadata.MergeLabels(labels, mp.Spec.PodLabels)

	sts := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      mp.Name,
			Namespace: mp.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.StatefulSetSpec{
			ServiceName: headlessServiceName,
			Replicas:    &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			PodManagementPolicy: appsv1.ParallelPodManagement,
			UpdateStrategy: appsv1.StatefulSetUpdateStrategy{
				Type: appsv1.RollingUpdateStatefulSetStrategyType,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      podLabels,
					Annotations: mp.Spec.PodAnnotations,
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: mp.Spec.ServiceAccountName,
					ImagePullSecrets:   mp.Spec.ImagePullSecrets,
					Containers: []corev1.Container{
						buildMultiPoolerContainer(mp),
						buildPgctldContainer(mp),
						buildPostgresContainer(mp),
					},
					Affinity:                  mp.Spec.Affinity,
					Tolerations:               mp.Spec.Tolerations,
					NodeSelector:              mp.Spec.NodeSelector,
					TopologySpreadConstraints: mp.Spec.TopologySpreadConstraints,
				},
			},
			VolumeClaimTemplates: buildVolumeClaimTemplates(mp),
		},
	}

	if err := ctrl.SetControllerReference(mp, sts, scheme); err != nil {
		return nil, fmt.Errorf("failed to set controller reference: %w", err)
	}

	return sts, nil
}

// buildMultiPoolerContainer creates the multipooler container spec.
func buildMultiPoolerContainer(mp *multigresv1alpha1.MultiPooler) corev1.Container {
	image := DefaultMultiPoolerImage
	if mp.Spec.MultiPooler.Image != "" {
		image = mp.Spec.MultiPooler.Image
	}

	return corev1.Container{
		Name:      "multipooler",
		Image:     image,
		Command:   mp.Spec.MultiPooler.Command,
		Args:      mp.Spec.MultiPooler.Args,
		Resources: mp.Spec.MultiPooler.Resources,
		Env:       buildMultiPoolerEnv(mp),
		Ports:     buildMultiPoolerContainerPorts(mp),
	}
}

// buildPgctldContainer creates the pgctld container spec.
func buildPgctldContainer(mp *multigresv1alpha1.MultiPooler) corev1.Container {
	image := DefaultPgctldImage
	if mp.Spec.Pgctld.Image != "" {
		image = mp.Spec.Pgctld.Image
	}

	return corev1.Container{
		Name:      "pgctld",
		Image:     image,
		Command:   mp.Spec.Pgctld.Command,
		Args:      mp.Spec.Pgctld.Args,
		Resources: mp.Spec.Pgctld.Resources,
		Env:       buildPgctldEnv(mp),
	}
}

// buildPostgresContainer creates the postgres container spec.
func buildPostgresContainer(mp *multigresv1alpha1.MultiPooler) corev1.Container {
	image := DefaultPostgresImage
	if mp.Spec.Postgres.Image != "" {
		image = mp.Spec.Postgres.Image
	}

	return corev1.Container{
		Name:      "postgres",
		Image:     image,
		Command:   mp.Spec.Postgres.Command,
		Args:      mp.Spec.Postgres.Args,
		Resources: mp.Spec.Postgres.Resources,
		Env:       buildPostgresEnv(mp),
		Ports:     buildPostgresContainerPorts(mp),
		VolumeMounts: []corev1.VolumeMount{
			{
				Name:      DataVolumeName,
				MountPath: DataMountPath,
			},
		},
	}
}

// buildVolumeClaimTemplates creates the PVC templates for postgres data storage.
func buildVolumeClaimTemplates(mp *multigresv1alpha1.MultiPooler) []corev1.PersistentVolumeClaim {
	if mp.Spec.VolumeClaimTemplate != nil {
		return []corev1.PersistentVolumeClaim{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: DataVolumeName,
				},
				Spec: *mp.Spec.VolumeClaimTemplate,
			},
		}
	}

	storageSize := DefaultStorageSize
	if mp.Spec.StorageSize != "" {
		storageSize = mp.Spec.StorageSize
	}

	return []corev1.PersistentVolumeClaim{
		storage.BuildPVCTemplate(DataVolumeName, mp.Spec.StorageClassName, storageSize),
	}
}
