package test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"

	"github.com/kubevirt/kubevirt-tekton-tasks/test/constants"
	"github.com/kubevirt/kubevirt-tekton-tasks/test/framework"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func createRegistryAndWait(f *framework.Framework, name string) error {
	ns := f.DeployNamespace
	labels := registryLabels(name)
	podSC, containerSC := ephemeralRegistrySecurityContexts(f, ns)
	deployment := buildRegistryDeployment(ns, name, labels, podSC, containerSC)
	if _, err := f.K8sClient.AppsV1().Deployments(ns).Create(context.Background(), deployment, metav1.CreateOptions{}); err != nil {
		return fmt.Errorf("could not create ephemeral registry deployment: %w", err)
	}
	service := buildRegistryService(ns, name, labels)
	if _, err := f.CoreV1Client.Services(ns).Create(context.Background(), service, metav1.CreateOptions{}); err != nil {
		return fmt.Errorf("could not create ephemeral registry service: %w", err)
	}
	return waitForDeploymentAvailable(f, ns, name, 3*time.Minute)
}

func registryLabels(name string) map[string]string {
	return map[string]string{"app.kubernetes.io/name": name}
}

func ephemeralRegistrySecurityContexts(f *framework.Framework, namespace string) (*corev1.PodSecurityContext, *corev1.SecurityContext) {
	// restricted SCC assigns a per-namespace UID/GID range; use the supplemental-groups base for runAsGroup/fsGroup
	ns, err := f.CoreV1Client.Namespaces().Get(context.Background(), namespace, metav1.GetOptions{})
	if err != nil {
		fmt.Fprintf(GinkgoWriter, "could not read namespace %q to tune registry securityContext: %v\n", namespace, err)
		return nil, nil
	}
	if gid, ok := registryGroupBase(ns); ok {
		return &corev1.PodSecurityContext{FSGroup: &gid}, &corev1.SecurityContext{RunAsGroup: &gid}
	}
	return nil, nil
}

func registryGroupBase(namespace *corev1.Namespace) (int64, bool) {
	if namespace == nil {
		return 0, false
	}
	for _, annotation := range []string{"openshift.io/sa.scc.supplemental-groups", "openshift.io/sa.scc.uid-range"} {
		if base, ok := parseRangeBase(namespace.Annotations[annotation]); ok {
			return base, true
		}
	}
	return 0, false
}

func parseRangeBase(value string) (int64, bool) {
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		return 0, false
	}
	base, err := strconv.ParseInt(parts[0], 10, 64)
	return base, err == nil
}

func buildRegistryDeployment(namespace, name string, labels map[string]string, podSC *corev1.PodSecurityContext, containerSC *corev1.SecurityContext) *appsv1.Deployment {
	replicas := int32(1)
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: labels},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					SecurityContext: podSC,
					Containers:      []corev1.Container{buildRegistryContainer(containerSC)},
					Volumes:         []corev1.Volume{{Name: "data", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}}},
				},
			},
		},
	}
}

func buildRegistryContainer(securityContext *corev1.SecurityContext) corev1.Container {
	return corev1.Container{
		Name:            "registry",
		Image:           registryImage,
		Ports:           []corev1.ContainerPort{{Name: "registry", ContainerPort: registryPort}},
		SecurityContext: securityContext,
		ReadinessProbe: &corev1.Probe{
			ProbeHandler:        corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/v2/", Port: intstr.FromString("registry")}},
			InitialDelaySeconds: 2,
			PeriodSeconds:       2,
		},
		VolumeMounts: []corev1.VolumeMount{{Name: "data", MountPath: "/var/lib/registry"}},
	}
}

func buildRegistryService(namespace, name string, labels map[string]string) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace, Labels: labels},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Type:     corev1.ServiceTypeClusterIP,
			Ports:    []corev1.ServicePort{{Name: "registry", Port: registryPort, TargetPort: intstr.FromString("registry")}},
		},
	}
}

func waitForDeploymentAvailable(f *framework.Framework, namespace, name string, timeout time.Duration) error {
	ctx := context.Background()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		deployment, err := f.K8sClient.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err == nil && deployment.Status.AvailableReplicas >= 1 {
			return nil
		}
		time.Sleep(constants.PollInterval)
	}
	return fmt.Errorf("deployment %q did not become available within %s", name, timeout)
}

func cleanupEphemeralRegistry(f *framework.Framework, name string) {
	if name == "" {
		return
	}
	ns := f.DeployNamespace
	propagation := metav1.DeletePropagationBackground
	if err := f.K8sClient.AppsV1().Deployments(ns).Delete(context.Background(), name, metav1.DeleteOptions{PropagationPolicy: &propagation}); err != nil {
		fmt.Fprintf(GinkgoWriter, "could not delete ephemeral registry deployment %q: %v\n", name, err)
	}
	if err := f.CoreV1Client.Services(ns).Delete(context.Background(), name, metav1.DeleteOptions{}); err != nil {
		fmt.Fprintf(GinkgoWriter, "could not delete ephemeral registry service %q: %v\n", name, err)
	}
}
