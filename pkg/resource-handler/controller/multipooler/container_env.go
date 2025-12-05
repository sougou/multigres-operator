package multipooler

import (
	"strconv"

	corev1 "k8s.io/api/core/v1"

	multigresv1alpha1 "github.com/numtide/multigres-operator/api/v1alpha1"
)

func buildMultiPoolerEnv(mp *multigresv1alpha1.MultiPooler) []corev1.EnvVar {
	return []corev1.EnvVar{
		{
			Name: "POD_NAME",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.name",
				},
			},
		},
		{
			Name: "POD_NAMESPACE",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.namespace",
				},
			},
		},
		{
			Name:  "CELL_NAME",
			Value: mp.Spec.CellName,
		},
		{
			Name:  "HTTP_PORT",
			Value: strconv.Itoa(int(getHTTPPort(mp))),
		},
		{
			Name:  "GRPC_PORT",
			Value: strconv.Itoa(int(getGRPCPort(mp))),
		},
		{
			Name:  "POSTGRES_PORT",
			Value: strconv.Itoa(int(getPostgresPort(mp))),
		},
	}
}

func buildPgctldEnv(mp *multigresv1alpha1.MultiPooler) []corev1.EnvVar {
	return []corev1.EnvVar{
		{
			Name: "POD_NAME",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.name",
				},
			},
		},
		{
			Name: "POD_NAMESPACE",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.namespace",
				},
			},
		},
		{
			Name:  "POSTGRES_PORT",
			Value: strconv.Itoa(int(getPostgresPort(mp))),
		},
	}
}

func buildPostgresEnv(mp *multigresv1alpha1.MultiPooler) []corev1.EnvVar {
	return []corev1.EnvVar{
		{
			Name:  "PGPORT",
			Value: strconv.Itoa(int(getPostgresPort(mp))),
		},
		{
			Name:  "PGDATA",
			Value: DataMountPath + "/pgdata",
		},
	}
}
