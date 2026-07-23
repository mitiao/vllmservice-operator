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

package v1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// VLLMServiceSpec defines the desired state of VLLMService
type VLLMServiceSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	ModelPath string `json:"modelPath"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	ModelName string `json:"modelName"`

	// +optional
	// +kubebuilder:default:=1
	// +kubebuilder:validation:Minimum=1
	Replicas *int32 `json:"replicas,omitempty"`

	// +optional
	RuntimeClassName string `json:"runtimeClassName,omitempty"`

	// +optional
	SchedulerName string `json:"schedulerName,omitempty"`

	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// HostIPC 表示是否让 Pod 使用宿主机的 IPC namespace。
	// 默认不启用。只有用户明确设置 hostIPC=true 时，operator 才会开启。
	// 一般单卡 vLLM 推理不需要开启；只有在明确需要共享宿主机 IPC 资源时才建议开启。
	// +optional
	HostIPC bool `json:"hostIPC,omitempty"`

	// +optional
	Labels map[string]string `json:"labels,omitempty"`

	// +optional
	// +kubebuilder:default:=8000
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`

	// EngineArgs表示vllm引擎启动参数。不填写时，operator会使用一组适合小显存实验环境的默认值
	// +optional
	EngineArgs *VLLMServiceEngineArgsSpec `json:"engineArgs,omitempty"`

	// startupProbe表示VLLM容器的启动探针配置
	// 只有startupProbe。enabled=true时，operator才会给容器添加startupProbe
	// +optional
	StartupProbe *VLLMServiceStartupProbeSpec `json:"startupProbe,omitempty"`

	// +optional
	LivenessProbe *VLLMServiceLivenessProbeSpec `json:"livenessProbe,omitempty"`

	// +optional
	ReadinessProbe *VLLMServiceReadinessProbeSpec `json:"readinessProbe,omitempty"`

	// Command specifies the container entrypoint command.
	// If not set, defaults to ["python3", "-m", "vllm.entrypoints.openai.api_server"].
	// Set this field if your image uses a different entrypoint.
	// +optional
	Command []string `json:"command,omitempty"`

	// Env specifies environment variables for the vLLM container.
	// If not set, no additional environment variables are injected.
	// +optional
	Env []corev1.EnvVar `json:"env,omitempty"`

	// +kubebuilder:validation:Required
	Resources corev1.ResourceRequirements `json:"resources"`

	// +kubebuilder:validation:Required
	Storage VLLMServiceStorageSpec `json:"storage"`
}

// VLLMServiceStatus defines the observed state of VLLMService.
type VLLMServiceStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the VLLMService resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// +optional
	Phase string `json:"phase,omitempty"`

	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// +optional
	DeploymentName string `json:"deploymentName,omitempty"`

	// +optional
	ServiceName string `json:"serviceName,omitempty"`

	// +optional
	Message string `json:"message,omitempty"`
}

type VLLMServiceStorageSpec struct {

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	PVCName string `json:"pvcName"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	MountPath string `json:"mountPath"`

	// +optional
	// +kubebuilder:default:=true
	ReadOnly *bool `json:"readOnly,omitempty"`

	// +optional
	SubPath string `json:"subPath,omitempty"`
}

type VLLMServiceEngineArgsSpec struct {
	// Dtype表示vllm加载模型权重和激活值时使用的数据类型。不填写时默认使用auto
	// +optional
	// +kubebuilder:validation:Enum=auto;half;float16;bfloat16;float;float32
	// +kubebuilder:default:=auto
	Dtype string `json:"dtype,omitempty"`

	// MaxModelLen 表示模型最大上下文长度，也就是输入token+输出token的总长度上限。不填写时默认使用4096
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default:=4096
	MaxModelLen *int32 `json:"maxModelLen,omitempty"`

	// GpuMemoryUtilization 表示当前vllm实例最多使用多少比例的GPU显存
	// 例如：0.75表示最多使用约75%的显存，不填写时默认使用0.75
	// +optional
	// +kubebuilder:validation:Pattern=`^(0(\.[0-9]+)?|1(\.0+)?)$`
	GPUMemoryUtilization string `json:"gpuMemoryUtilization,omitempty"`

	// MaxNumSeqs 表示vllm 一次调度迭代中最多处理多少个请求序列。可以粗略理解为推理batch size上限之一。 不填写时默认使用8
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default:=8
	MaxNumSeqs *int32 `json:"maxNumSeqs,omitempty"`

	// MaxNumBatchedTokens 表示vllm一次推理迭代中最多能处理的token数量上限（--max-num-batched-tokens）
	// 不填写时默认使用5120
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default:=5120
	MaxNumBatchedTokens *int32 `json:"maxNumBatchedTokens,omitempty"`

	// TensorParallelSize 表示张量并行度（--tensor-parallel-size / -tp）
	// 不填写时默认使用1（不启用张量并行）
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default:=1
	TensorParallelSize *int32 `json:"tensorParallelSize,omitempty"`

	// TrustRemoteCode 表示是否信任HuggingFace远程代码（--trust-remote-code）
	// 不填写时不添加该参数
	// +optional
	// +kubebuilder:default:=false
	TrustRemoteCode bool `json:"trustRemoteCode,omitempty"`
}

type VLLMServiceStartupProbeSpec struct {
	// Enabled表示是否启用startupProbe。 只有enabled=true时，operator才会给vllm容器添加startupProbe
	// 不填写、false或者startupProbe为空对象时，都不会启动startupProbe
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// Path表示startupProbe访问的HTTP路径
	// enabled=true且未填写时，Controller默认使用/health
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Pattern:="^/.*"
	Path string `json:"path,omitempty"`

	// InitialDelaySeconds 表示容器启动后，延迟多少秒才开始执行startupProbe
	// enabled=true且未填写时，Controller默认使用30秒
	// +optional
	// +kubebuilder:validation:Minimum=0
	InitialDelaySeconds *int32 `json:"initialDelaySeconds,omitempty"`

	// PeriodSeconds 表示每隔多少秒执行一次探测
	// enabled=true且未填写时，controller默认使用10秒
	// +optional
	// +kubebuilder:validation:Minimum=1
	PeriodSeconds *int32 `json:"periodSeconds,omitempty"`

	// TimeoutSeconds表示每次探测最多等待多少秒。
	// enabled=true 且未填写时，Controller默认使用5秒
	// +optional
	// +kubebuilder:validation:Minimum=1
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

	// FailureThreshold 表示连续失败多少次后认为启动失败
	// enabled=true 且未填写时，Controller默认使用60次
	// +optional
	// +kubebuilder:validation:Minimum=1
	FailureThreshold *int32 `json:"failureThreshold,omitempty"`
}

type VLLMServiceLivenessProbeSpec struct {
	// Enabled 表示是否启用livenessProbe。
	// 只有enabled=true时，operator才会给vllm容器添加livenessProbe
	// 不填写，flase或者livenessProbe为空对象时，都不会启用livenessProbe
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// Path 表示livenessProbe访问的HTTP路径
	// enabled=true且未填写时，controller默认使用/health
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Pattern:="^/.*"
	Path string `json:"path,omitempty"`

	// InitialDelaySeconds 表示容器启动后，延迟多少秒才开始执行livenessProbe
	//  enabled=true 且未填写时，Controller默认使用30秒。
	// 如果同时启用了startupProbe, livenessProbe会等startupProbe成功后才真正生效
	// +optional
	// +kubebuilder:validation:Minimum=0
	InitialDelaySeconds *int32 `json:"initialDelaySeconds,omitempty"`

	// PeriodSeconds 表示每隔多少秒执行一次探测
	// enabled=true 且未填写时，Controller默认使用30秒
	// +optional
	// +kubebuilder:validation:Minimum=1
	PeriodSeconds *int32 `json:"periodSeconds,omitempty"`

	// TimeoutSeconds 表示每次探测最多等待多少秒
	// enabled=true 且未填写时，Controller默认使用5秒
	// +optional
	// +kubebuilder:validation:Minimum=1
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

	// FailuerThreshold 表示连续失败多少次后认为容器不健康
	// enabled=true且未填写时，Controller默认使用3次
	// livenessProbe 失败达到该阈值后，kubelet会重启容器
	// +optional
	// +kubebuilder:validation:Minimum=1
	FailureThreshold *int32 `json:"failureThreshold,omitempty"`
}

type VLLMServiceReadinessProbeSpec struct {
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Pattern:="^/.*"
	Path string `json:"path,omitempty"`

	// +optional
	// +kubebuilder:validation:Minimum=0
	InitialDelaySeconds *int32 `json:"initialDelaySeconds,omitempty"`

	// +optional
	// +kubebuilder:validation:Minimum=1
	PeriodSeconds *int32 `json:"periodSeconds,omitempty"`

	// +optional
	// +kubebuilder:validation:Minimum=1
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

	// +optional
	// +kubebuilder:validation:Minimum=1
	FailureThreshold *int32 `json:"failureThreshold,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// VLLMService is the Schema for the vllmservices API
type VLLMService struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of VLLMService
	// +required
	Spec VLLMServiceSpec `json:"spec"`

	// status defines the observed state of VLLMService
	// +optional
	Status VLLMServiceStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// VLLMServiceList contains a list of VLLMService
type VLLMServiceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []VLLMService `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &VLLMService{}, &VLLMServiceList{})
		return nil
	})
}
