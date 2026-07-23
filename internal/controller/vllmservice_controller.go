/*
Copyright 2026.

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

package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	log "sigs.k8s.io/controller-runtime/pkg/log"

	aiinfrav1 "github.com/mitiao/vllmservice-operator/api/v1"
)

// VLLMServiceReconciler reconciles a VLLMService object
type VLLMServiceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=aiinfra.example.com,resources=vllmservices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=aiinfra.example.com,resources=vllmservices/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=aiinfra.example.com,resources=vllmservices/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the VLLMService object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.24.1/pkg/reconcile
func (r *VLLMServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	vllmService := &aiinfrav1.VLLMService{}
	if err := r.Get(ctx, req.NamespacedName, vllmService); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// deployment
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vllmService.Name,
			Namespace: vllmService.Namespace,
		},
	}

	operation, err := controllerutil.CreateOrUpdate(ctx, r.Client, deployment, func() error {
		selectorLabels := selectorLabelsForVLLMService(vllmService.Name)
		objectLabels := labelsForVLLMService(vllmService)

		deployment.Labels = objectLabels

		if deployment.Spec.Selector == nil {
			deployment.Spec.Selector = &metav1.LabelSelector{
				MatchLabels: selectorLabels,
			}
		}

		deployment.Spec.Replicas = replicasFor(vllmService)
		deployment.Spec.Template = buildPodTemplate(vllmService)
		deployment.Spec.RevisionHistoryLimit = int32Ptr(10)
		deployment.Spec.ProgressDeadlineSeconds = int32Ptr(600)

		return controllerutil.SetControllerReference(vllmService, deployment, r.Scheme)
	})

	if err != nil {
		logger.Error(err, "Failed to create or update deployment")
		return ctrl.Result{}, err
	}

	logger.Info(
		"Deployment sync complete",
		"operation", operation,
		"namespace", deployment.Namespace,
		"name", deployment.Name,
	)

	// service
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vllmService.Name,
			Namespace: vllmService.Namespace,
		},
	}

	serviceOperation, err := controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
		service.Labels = labelsForVLLMService(vllmService)

		service.Spec.Type = corev1.ServiceTypeClusterIP
		service.Spec.Selector = selectorLabelsForVLLMService(vllmService.Name)
		service.Spec.Ports = []corev1.ServicePort{
			{
				Name:       "http",
				Protocol:   corev1.ProtocolTCP,
				Port:       portFor(vllmService),
				TargetPort: intstr.FromString("http"),
			},
		}

		return controllerutil.SetControllerReference(vllmService, service, r.Scheme)
	})

	if err != nil {
		logger.Error(err, "Failed to create or update service")
		return ctrl.Result{}, err
	}

	logger.Info(
		"Service sync complete",
		"operation", serviceOperation,
		"namespace", service.Namespace,
		"name", service.Name,
	)

	return ctrl.Result{}, nil
}

func selectorLabelsForVLLMService(name string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":     "vllmservice",
		"app.kubernetes.io/instance": name,
	}
}

func labelsForVLLMService(vllmService *aiinfrav1.VLLMService) map[string]string {
	labels := make(map[string]string)

	for key, value := range vllmService.Spec.Labels {
		labels[key] = value
	}

	labels["app.kubernetes.io/name"] = "vllmservice"
	labels["app.kubernetes.io/instance"] = vllmService.Name
	labels["app.kubernetes.io/managed-by"] = "vllmservice-operator"

	return labels
}

func replicasFor(vllmService *aiinfrav1.VLLMService) *int32 {
	replicas := int32(1)
	if vllmService.Spec.Replicas != nil {
		replicas = *vllmService.Spec.Replicas
	}
	return &replicas
}

func portFor(vllmService *aiinfrav1.VLLMService) int32 {
	return vllmService.Spec.Port
}

func buildPodTemplate(vllmService *aiinfrav1.VLLMService) corev1.PodTemplateSpec {
	objectLabels := labelsForVLLMService(vllmService)

	container := buildVLLMContainer(vllmService)

	volumes, volumeMounts := buildModelVolumesAndMounts(vllmService)
	container.VolumeMounts = volumeMounts

	schedulerName := corev1.DefaultSchedulerName
	if vllmService.Spec.SchedulerName != "" {
		schedulerName = vllmService.Spec.SchedulerName
	}

	podSpec := corev1.PodSpec{
		Containers:                    []corev1.Container{container},
		Volumes:                       volumes,
		RestartPolicy:                 corev1.RestartPolicyAlways,
		DNSPolicy:                     corev1.DNSClusterFirst,
		SchedulerName:                 schedulerName,
		TerminationGracePeriodSeconds: int64Ptr(30),
		EnableServiceLinks:            boolPtr(true),
		HostIPC:                       vllmService.Spec.HostIPC,
	}

	if vllmService.Spec.RuntimeClassName != "" {
		podSpec.RuntimeClassName = &vllmService.Spec.RuntimeClassName
	}

	if len(vllmService.Spec.NodeSelector) > 0 {
		podSpec.NodeSelector = vllmService.Spec.NodeSelector
	}

	return corev1.PodTemplateSpec{
		ObjectMeta: metav1.ObjectMeta{
			Labels: objectLabels,
		},
		Spec: podSpec,
	}
}

func buildVLLMContainer(vllmService *aiinfrav1.VLLMService) corev1.Container {
	port := portFor(vllmService)

	args := []string{
		"--model", vllmService.Spec.ModelPath,
		"--served-model-name", vllmService.Spec.ModelName,
		"--host", "0.0.0.0",
	}
	if port > 0 {
		args = append(args, "--port", fmt.Sprintf("%d", port))
	}
	if v := dtypeFor(vllmService); v != "" {
		args = append(args, "--dtype", v)
	}
	if v := maxModelLenFor(vllmService); v > 0 {
		args = append(args, "--max-model-len", fmt.Sprintf("%d", v))
	}
	if v := gpuMemoryUtilizationFor(vllmService); v != "" {
		args = append(args, "--gpu-memory-utilization", v)
	}
	if v := maxNumSeqsFor(vllmService); v > 0 {
		args = append(args, "--max-num-seqs", fmt.Sprintf("%d", v))
	}
	if v := maxNumBatchedTokensFor(vllmService); v > 0 {
		args = append(args, "--max-num-batched-tokens", fmt.Sprintf("%d", v))
	}
	if tp := tensorParallelSizeFor(vllmService); tp > 1 {
		args = append(args, "--tensor-parallel-size", fmt.Sprintf("%d", tp))
	}
	if trustRemoteCodeFor(vllmService) {
		args = append(args, "--trust-remote-code")
	}

	container := corev1.Container{
		Name:            "vllm",
		Image:           vllmService.Spec.Image,
		ImagePullPolicy: corev1.PullIfNotPresent,
		Command:         commandFor(vllmService),
		Env:             envFor(vllmService),
		Args:            args,
		Ports: []corev1.ContainerPort{
			{
				Name:          "http",
				ContainerPort: port,
				Protocol:      corev1.ProtocolTCP,
			},
		},
		Resources: vllmService.Spec.Resources,
	}

	if startupProbeEnabled(vllmService) {
		container.StartupProbe = buildVLLMStartupProbe(vllmService)
	}
	if livenessProbeEnabled(vllmService) {
		container.LivenessProbe = buildVLLMLivenessProbe(vllmService)
	}
	if readinessProbeEnabled(vllmService) {
		container.ReadinessProbe = buildVLLMReadinessProbe(vllmService)
	}

	return container
}

// StartupProbe
func startupProbeEnabled(vllmService *aiinfrav1.VLLMService) bool {
	return vllmService.Spec.StartupProbe != nil && vllmService.Spec.StartupProbe.Enabled
}

func buildVLLMStartupProbe(vllmService *aiinfrav1.VLLMService) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path: startupProbePathFor(vllmService),
				Port: intstr.FromString("http"),
			},
		},
		InitialDelaySeconds: startupProbeInitialDelaySecondsFor(vllmService),
		PeriodSeconds:       startupProbePeriodSecondsFor(vllmService),
		TimeoutSeconds:      startupProbeTimeoutSecondsFor(vllmService),
		FailureThreshold:    startupProbeFailureThresholdFor(vllmService),
	}
}

func startupProbePathFor(vllmService *aiinfrav1.VLLMService) string {
	if vllmService.Spec.StartupProbe == nil || vllmService.Spec.StartupProbe.Path == "" {
		return "/health"
	}

	return vllmService.Spec.StartupProbe.Path
}

func startupProbeInitialDelaySecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.StartupProbe == nil || vllmService.Spec.StartupProbe.InitialDelaySeconds == nil {
		return 30
	}
	return *vllmService.Spec.StartupProbe.InitialDelaySeconds
}

func startupProbePeriodSecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.StartupProbe == nil || vllmService.Spec.StartupProbe.PeriodSeconds == nil {
		return 10
	}
	return *vllmService.Spec.StartupProbe.PeriodSeconds
}

func startupProbeTimeoutSecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.StartupProbe == nil || vllmService.Spec.StartupProbe.TimeoutSeconds == nil {
		return 5
	}
	return *vllmService.Spec.StartupProbe.TimeoutSeconds
}

func startupProbeFailureThresholdFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.StartupProbe == nil || vllmService.Spec.StartupProbe.FailureThreshold == nil {
		return 60
	}
	return *vllmService.Spec.StartupProbe.FailureThreshold
}

// LivenessProbe
func livenessProbeEnabled(vllmService *aiinfrav1.VLLMService) bool {
	return vllmService.Spec.LivenessProbe != nil && vllmService.Spec.LivenessProbe.Enabled
}

func buildVLLMLivenessProbe(vllmService *aiinfrav1.VLLMService) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path: livenessProbePathFor(vllmService),
				Port: intstr.FromString("http"),
			},
		},
		InitialDelaySeconds: livenessProbeInitialDelaySecondsFor(vllmService),
		PeriodSeconds:       livenessProbePeriodSecondsFor(vllmService),
		TimeoutSeconds:      livenessProbeTimeoutSecondsFor(vllmService),
		FailureThreshold:    livenessProbeFailureThresholdFor(vllmService),
	}
}

func livenessProbePathFor(vllmService *aiinfrav1.VLLMService) string {
	if vllmService.Spec.LivenessProbe == nil || vllmService.Spec.LivenessProbe.Path == "" {
		return "/health"
	}
	return vllmService.Spec.LivenessProbe.Path
}

func livenessProbeInitialDelaySecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.LivenessProbe == nil || vllmService.Spec.LivenessProbe.InitialDelaySeconds == nil {
		return 30
	}
	return *vllmService.Spec.LivenessProbe.InitialDelaySeconds
}

func livenessProbePeriodSecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.LivenessProbe == nil || vllmService.Spec.LivenessProbe.PeriodSeconds == nil {
		return 30
	}
	return *vllmService.Spec.LivenessProbe.PeriodSeconds
}

func livenessProbeTimeoutSecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.LivenessProbe == nil || vllmService.Spec.LivenessProbe.TimeoutSeconds == nil {
		return 5
	}
	return *vllmService.Spec.LivenessProbe.TimeoutSeconds
}

func livenessProbeFailureThresholdFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.LivenessProbe == nil || vllmService.Spec.LivenessProbe.FailureThreshold == nil {
		return 3
	}
	return *vllmService.Spec.LivenessProbe.FailureThreshold
}

// ReadinessProbe
func readinessProbeEnabled(vllmService *aiinfrav1.VLLMService) bool {
	return vllmService.Spec.ReadinessProbe != nil && vllmService.Spec.ReadinessProbe.Enabled
}

func buildVLLMReadinessProbe(vllmService *aiinfrav1.VLLMService) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path: readinessProbePathFor(vllmService),
				Port: intstr.FromString("http"),
			},
		},
		InitialDelaySeconds: readinessProbeInitialDelaySecondsFor(vllmService),
		PeriodSeconds:       readinessProbePeriodSecondsFor(vllmService),
		TimeoutSeconds:      readinessProbeTimeoutSecondsFor(vllmService),
		FailureThreshold:    readinessProbeFailureThresholdFor(vllmService),
	}
}

func readinessProbePathFor(vllmService *aiinfrav1.VLLMService) string {
	if vllmService.Spec.ReadinessProbe == nil || vllmService.Spec.ReadinessProbe.Path == "" {
		return "/health"
	}
	return vllmService.Spec.ReadinessProbe.Path
}

func readinessProbeInitialDelaySecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.ReadinessProbe == nil || vllmService.Spec.ReadinessProbe.InitialDelaySeconds == nil {
		return 30
	}
	return *vllmService.Spec.ReadinessProbe.InitialDelaySeconds
}

func readinessProbePeriodSecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.ReadinessProbe == nil || vllmService.Spec.ReadinessProbe.PeriodSeconds == nil {
		return 30
	}
	return *vllmService.Spec.ReadinessProbe.PeriodSeconds
}

func readinessProbeTimeoutSecondsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.ReadinessProbe == nil || vllmService.Spec.ReadinessProbe.TimeoutSeconds == nil {
		return 5
	}
	return *vllmService.Spec.ReadinessProbe.TimeoutSeconds
}

func readinessProbeFailureThresholdFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.ReadinessProbe == nil || vllmService.Spec.ReadinessProbe.FailureThreshold == nil {
		return 3
	}
	return *vllmService.Spec.ReadinessProbe.FailureThreshold
}

func buildModelVolumesAndMounts(vllmService *aiinfrav1.VLLMService) ([]corev1.Volume, []corev1.VolumeMount) {
	storage := vllmService.Spec.Storage

	if storage.PVCName == "" {
		return nil, nil
	}

	mountPath := storage.MountPath
	if mountPath == "" {
		mountPath = "/data/models"
	}

	readOnly := readOnlyFor(storage)

	volumeName := "model-storage"

	volumes := []corev1.Volume{
		{
			Name: volumeName,
			VolumeSource: corev1.VolumeSource{
				PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
					ClaimName: storage.PVCName,
					ReadOnly:  readOnly,
				},
			},
		},
	}

	volumeMount := corev1.VolumeMount{
		Name:      volumeName,
		MountPath: mountPath,
		ReadOnly:  readOnly,
	}

	if storage.SubPath != "" {
		volumeMount.SubPath = storage.SubPath
	}

	volumeMounts := []corev1.VolumeMount{volumeMount}

	return volumes, volumeMounts
}

func int32Ptr(v int32) *int32 {
	return &v
}

func int64Ptr(v int64) *int64 {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func readOnlyFor(storage aiinfrav1.VLLMServiceStorageSpec) bool {
	if storage.ReadOnly == nil {
		return true
	}

	return *storage.ReadOnly
}

func commandFor(vllmService *aiinfrav1.VLLMService) []string {
	if len(vllmService.Spec.Command) > 0 {
		return vllmService.Spec.Command
	}
	return []string{"python3", "-m", "vllm.entrypoints.openai.api_server"}
}

func envFor(vllmService *aiinfrav1.VLLMService) []corev1.EnvVar {
	env := []corev1.EnvVar{
		{
			Name:  "LD_LIBRARY_PATH",
			Value: "/usr/local/corex/lib:/usr/local/corex/lib64:$LD_LIBRARY_PATH",
		},
		{
			Name:  "PATH",
			Value: "/usr/local/corex/bin/:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:$PATH",
		},
	}
	env = append(env, vllmService.Spec.Env...)
	return env
}

func dtypeFor(vllmService *aiinfrav1.VLLMService) string {
	if vllmService.Spec.EngineArgs == nil {
		return ""
	}
	return vllmService.Spec.EngineArgs.Dtype
}

func maxModelLenFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.EngineArgs == nil || vllmService.Spec.EngineArgs.MaxModelLen == nil {
		return 0
	}
	return *vllmService.Spec.EngineArgs.MaxModelLen
}

func gpuMemoryUtilizationFor(vllmService *aiinfrav1.VLLMService) string {
	if vllmService.Spec.EngineArgs == nil {
		return ""
	}
	return vllmService.Spec.EngineArgs.GPUMemoryUtilization
}

func maxNumSeqsFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.EngineArgs == nil || vllmService.Spec.EngineArgs.MaxNumSeqs == nil {
		return 0
	}
	return *vllmService.Spec.EngineArgs.MaxNumSeqs
}

func maxNumBatchedTokensFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.EngineArgs == nil || vllmService.Spec.EngineArgs.MaxNumBatchedTokens == nil {
		return 0
	}
	return *vllmService.Spec.EngineArgs.MaxNumBatchedTokens
}

func tensorParallelSizeFor(vllmService *aiinfrav1.VLLMService) int32 {
	if vllmService.Spec.EngineArgs == nil || vllmService.Spec.EngineArgs.TensorParallelSize == nil {
		return 0
	}
	return *vllmService.Spec.EngineArgs.TensorParallelSize
}

func trustRemoteCodeFor(vllmService *aiinfrav1.VLLMService) bool {
	return vllmService.Spec.EngineArgs != nil && vllmService.Spec.EngineArgs.TrustRemoteCode
}

func phaseAndMessageFromDeployment(deployment *appsv1.Deployment) (string, string) {
	desiredReplicas := int32(1)
	if deployment.Spec.Replicas != nil {
		desiredReplicas = *deployment.Spec.Replicas
	}

	for _, condition := range deployment.Status.Conditions {
		if condition.Type == appsv1.DeploymentReplicaFailure &&
			condition.Status == corev1.ConditionTrue {
			return "failed", fmt.Sprintf(
				"Deployment %s failed to create: %s",
				deployment.Name,
				condition.Message,
			)
		}
	}

	if desiredReplicas > 0 && deployment.Status.ReadyReplicas >= desiredReplicas {
		return "Running", fmt.Sprintf(
			"Deployment %s is ready: readyReplicas=%d/%d",
			deployment.Name,
			deployment.Status.ReadyReplicas,
			desiredReplicas,
		)
	}

	return "Pending", fmt.Sprintf(
		"Deployment %s is starting: readyReplicas=%d/%d",
		deployment.Name,
		deployment.Status.ReadyReplicas,
		desiredReplicas,
	)
}

func (r *VLLMServiceReconciler) updateVLLMServiceStatus(
	ctx context.Context,
	vllmservice *aiinfrav1.VLLMService,
	deployment *appsv1.Deployment,
	service *corev1.Service,
) error {
	phase, message := phaseAndMessageFromDeployment(deployment)

	serviceName := ""
	if service != nil {
		serviceName = service.Name
	}

	if vllmservice.Status.Phase == phase &&
		vllmservice.Status.ReadyReplicas == deployment.Status.ReadyReplicas &&
		vllmservice.Status.DeploymentName == deployment.Name &&
		vllmservice.Status.ServiceName == serviceName &&
		vllmservice.Status.Message == message {
		return nil
	}

	vllmservice.Status.Phase = phase
	vllmservice.Status.ReadyReplicas = deployment.Status.ReadyReplicas
	vllmservice.Status.DeploymentName = deployment.Name
	vllmservice.Status.ServiceName = serviceName
	vllmservice.Status.Message = message

	return r.Status().Update(ctx, vllmservice)
}

// SetupWithManager sets up the controller with the Manager.
func (r *VLLMServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&aiinfrav1.VLLMService{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("vllmservice").
		Complete(r)
}
