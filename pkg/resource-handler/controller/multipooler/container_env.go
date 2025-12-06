package multipooler

import (
	"strconv"

	corev1 "k8s.io/api/core/v1"

	multigresv1alpha1 "github.com/numtide/multigres-operator/api/v1alpha1"
)

// mergeEnvVars merges user-provided env vars with defaults.
// User-provided vars take precedence over defaults.
func mergeEnvVars(defaults, userEnv []corev1.EnvVar) []corev1.EnvVar {
	// Create a map of user env var names for quick lookup
	userEnvNames := make(map[string]bool)
	for _, env := range userEnv {
		userEnvNames[env.Name] = true
	}

	// Start with defaults that aren't overridden by user
	result := make([]corev1.EnvVar, 0, len(defaults)+len(userEnv))
	for _, env := range defaults {
		if !userEnvNames[env.Name] {
			result = append(result, env)
		}
	}

	// Append all user env vars
	result = append(result, userEnv...)
	return result
}

func buildMultiPoolerEnv(mp *multigresv1alpha1.MultiPooler) []corev1.EnvVar {
	defaults := []corev1.EnvVar{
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
	return mergeEnvVars(defaults, mp.Spec.MultiPooler.Env)
}

func buildPgctldEnv(mp *multigresv1alpha1.MultiPooler) []corev1.EnvVar {
	defaults := []corev1.EnvVar{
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
	return mergeEnvVars(defaults, mp.Spec.Pgctld.Env)
}

func buildPostgresEnv(mp *multigresv1alpha1.MultiPooler) []corev1.EnvVar {
	defaults := []corev1.EnvVar{
		{
			Name:  "PGPORT",
			Value: strconv.Itoa(int(getPostgresPort(mp))),
		},
		{
			Name:  "PGDATA",
			Value: DataMountPath + "/pgdata",
		},
	}
	return mergeEnvVars(defaults, mp.Spec.Postgres.Env)
}
