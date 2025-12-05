package multipooler

import (
	corev1 "k8s.io/api/core/v1"

	multigresv1alpha1 "github.com/numtide/multigres-operator/api/v1alpha1"
)

const (
	DefaultHTTPPort     int32 = 15200
	DefaultGRPCPort     int32 = 15270
	DefaultPostgresPort int32 = 5432
)

func getHTTPPort(mp *multigresv1alpha1.MultiPooler) int32 {
	if mp.Spec.HTTPPort > 0 {
		return mp.Spec.HTTPPort
	}
	return DefaultHTTPPort
}

func getGRPCPort(mp *multigresv1alpha1.MultiPooler) int32 {
	if mp.Spec.GRPCPort > 0 {
		return mp.Spec.GRPCPort
	}
	return DefaultGRPCPort
}

func getPostgresPort(mp *multigresv1alpha1.MultiPooler) int32 {
	if mp.Spec.PostgresPort > 0 {
		return mp.Spec.PostgresPort
	}
	return DefaultPostgresPort
}

func buildMultiPoolerContainerPorts(mp *multigresv1alpha1.MultiPooler) []corev1.ContainerPort {
	return []corev1.ContainerPort{
		{
			Name:          "http",
			ContainerPort: getHTTPPort(mp),
			Protocol:      corev1.ProtocolTCP,
		},
		{
			Name:          "grpc",
			ContainerPort: getGRPCPort(mp),
			Protocol:      corev1.ProtocolTCP,
		},
	}
}

func buildPostgresContainerPorts(mp *multigresv1alpha1.MultiPooler) []corev1.ContainerPort {
	return []corev1.ContainerPort{
		{
			Name:          "postgres",
			ContainerPort: getPostgresPort(mp),
			Protocol:      corev1.ProtocolTCP,
		},
	}
}

func buildServicePorts(mp *multigresv1alpha1.MultiPooler) []corev1.ServicePort {
	return []corev1.ServicePort{
		{
			Name:     "http",
			Port:     getHTTPPort(mp),
			Protocol: corev1.ProtocolTCP,
		},
		{
			Name:     "grpc",
			Port:     getGRPCPort(mp),
			Protocol: corev1.ProtocolTCP,
		},
		{
			Name:     "postgres",
			Port:     getPostgresPort(mp),
			Protocol: corev1.ProtocolTCP,
		},
	}
}
