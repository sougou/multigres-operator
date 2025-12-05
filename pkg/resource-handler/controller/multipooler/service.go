package multipooler

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"

	multigresv1alpha1 "github.com/numtide/multigres-operator/api/v1alpha1"
	"github.com/numtide/multigres-operator/pkg/resource-handler/controller/metadata"
)

func BuildHeadlessService(
	mp *multigresv1alpha1.MultiPooler,
	scheme *runtime.Scheme,
) (*corev1.Service, error) {
	labels := metadata.BuildStandardLabels(mp.Name, ComponentName, mp.Spec.CellName)

	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      mp.Name + "-headless",
			Namespace: mp.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			ClusterIP:                corev1.ClusterIPNone,
			Selector:                 labels,
			Ports:                    buildServicePorts(mp),
			PublishNotReadyAddresses: true,
		},
	}

	if err := ctrl.SetControllerReference(mp, svc, scheme); err != nil {
		return nil, fmt.Errorf("failed to set controller reference: %w", err)
	}

	return svc, nil
}

func BuildClientService(
	mp *multigresv1alpha1.MultiPooler,
	scheme *runtime.Scheme,
) (*corev1.Service, error) {
	labels := metadata.BuildStandardLabels(mp.Name, ComponentName, mp.Spec.CellName)

	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      mp.Name,
			Namespace: mp.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: labels,
			Ports:    buildServicePorts(mp),
		},
	}

	if err := ctrl.SetControllerReference(mp, svc, scheme); err != nil {
		return nil, fmt.Errorf("failed to set controller reference: %w", err)
	}

	return svc, nil
}
