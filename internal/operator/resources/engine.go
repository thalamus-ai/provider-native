// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"fmt"
	"slices"
	"strconv"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/thalamus-ai/provider-native/api/v1alpha1"
	"github.com/thalamus-ai/provider-native/internal/operator/resources/helpers"
)

const (
	// engineHTTPPort is the TCP port the engine listens on.
	engineHTTPPort = 8000
	// engineKVEventsPort is the per-pod ZMQ port vLLM publishes KV events on.
	engineKVEventsPort = 5556
	// engineKVReplayPort is the per-pod ZMQ port vLLM serves KV-event replays on.
	engineKVReplayPort = 5559
)

// ubuntuNobody is the Ubuntu "nobody" uid/gid.
const ubuntuNobody int64 = 65534

// BuildEngineDeployment returns the desired Deployment for the inference engine.
func BuildEngineDeployment(model *v1alpha1.Model, artifact *v1alpha1.ModelArtifact) (*appsv1.Deployment, error) {
	// TODO: defaulted fields can't be cleared from the engine configuration in the Model CR
	podSpec, err := helpers.MergePodSpecs(defaultEnginePodSpec(), &model.Spec.Serving.Engine)
	if err != nil {
		return nil, err
	}

	// Set after the merge so the Model can't override the engine identity or token.
	podSpec.ServiceAccountName = ""
	podSpec.DeprecatedServiceAccount = ""
	podSpec.AutomountServiceAccountToken = new(false)

	if artifact != nil {
		c := helpers.GetContainerByName(&podSpec, "engine")
		if artifact.UsesPVC() {
			podSpec.Volumes = setVolume(podSpec.Volumes, ModelVolume(artifact))
		} else {
			podSpec.Volumes = setVolume(podSpec.Volumes, modelEmptyDirVolume())
			initContainers := modelDownloadInitContainers(c, artifact)
			for _, v := range downloadCacheVolumes(initContainers) {
				podSpec.Volumes = setVolume(podSpec.Volumes, v)
			}
			// Prepend so the weights are in place before any user init container runs.
			podSpec.InitContainers = append(initContainers, podSpec.InitContainers...)
		}
		c.VolumeMounts = setVolumeMount(c.VolumeMounts, modelVolumeMount())
		// Prepend the model path after the merge so user args cannot drop it.
		c.Args = append([]string{baseModelPath}, c.Args...)
		if artifact.DraftRepoID() != "" {
			// Append last so the artifact's draft overrides any user-provided --spec-model.
			c.Args = append(c.Args, "--spec-model="+draftModelPath)
		}
		c.Args = append(c.Args, defaultEngineArgs...)
	}

	labels := engineLabels(model)

	return &appsv1.Deployment{
		Name:      model.EngineName(),
		Namespace: model.Namespace,
		Spec: appsv1.DeploymentSpec{
			Replicas: &model.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec:       podSpec,
			},
		},
	}, nil
}

var defaultEngineArgs = []string{
	`--kv-events-config={"enable_kv_cache_events":true,"publisher":"zmq","endpoint":"$(KV_EVENTS_ENDPOINT)","replay_endpoint":"$(KV_EVENTS_REPLAY_ENDPOINT)","topic":"kv@$(POD_IP):$(POD_PORT)@` + baseModelPath + `"}`,
}

// cacheEnv redirects caches to the writable cache volume.
var cacheEnv = []corev1.EnvVar{
	{Name: "HOME", Value: "/cache"},
	{Name: "HF_HOME", Value: "/cache/huggingface"},
	{Name: "XDG_CACHE_HOME", Value: "/cache"},
}

var defaultEngineEnv = slices.Concat(cacheEnv, []corev1.EnvVar{
	// Skip model name validation so alias changes don't require an engine restart.
	{Name: "VLLM_SKIP_MODEL_NAME_VALIDATION", Value: "1"},
	{Name: "POD_IP", ValueFrom: &corev1.EnvVarSource{FieldRef: &corev1.ObjectFieldSelector{FieldPath: "status.podIP"}}},
	{Name: "POD_PORT", Value: strconv.Itoa(engineHTTPPort)},
	{Name: "KV_EVENTS_ENDPOINT", Value: fmt.Sprintf("tcp://*:%d", engineKVEventsPort)},
	{Name: "KV_EVENTS_REPLAY_ENDPOINT", Value: fmt.Sprintf("tcp://*:%d", engineKVReplayPort)},
})

// defaultEnginePodSpec is the out-of-the-box engine pod spec, merged with spec.serving.engine.
func defaultEnginePodSpec() *corev1.PodSpec {
	container := corev1.Container{
		Name: "engine",
		Env:  defaultEngineEnv,
		Ports: []corev1.ContainerPort{
			{Name: "http", ContainerPort: engineHTTPPort, Protocol: corev1.ProtocolTCP},
			{Name: "kv-events", ContainerPort: engineKVEventsPort, Protocol: corev1.ProtocolTCP},
			{Name: "kv-replay", ContainerPort: engineKVReplayPort, Protocol: corev1.ProtocolTCP},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "cache", MountPath: "/cache"},
			{Name: "dshm", MountPath: "/dev/shm"},
			{Name: "tmp", MountPath: "/tmp"},
		},
		SecurityContext: hardenedContainerSecurityContext(ubuntuNobody),

		StartupProbe: &corev1.Probe{
			HTTPGet: &corev1.HTTPGetAction{
				Path: "/v1/models",
				Port: intstr.FromInt32(engineHTTPPort),
			},
			InitialDelaySeconds: 60,
			PeriodSeconds:       10,
			TimeoutSeconds:      5,
			FailureThreshold:    360,
		},
		LivenessProbe: &corev1.Probe{
			HTTPGet: &corev1.HTTPGetAction{
				Path: "/health",
				Port: intstr.FromInt32(engineHTTPPort),
			},
			PeriodSeconds:    10,
			TimeoutSeconds:   5,
			FailureThreshold: 3,
		},
		ReadinessProbe: &corev1.Probe{
			HTTPGet: &corev1.HTTPGetAction{
				Path: "/v1/models",
				Port: intstr.FromInt32(engineHTTPPort),
			},
			PeriodSeconds:    5,
			TimeoutSeconds:   2,
			FailureThreshold: 3,
		}}

	return &corev1.PodSpec{
		Containers: []corev1.Container{container},
		Volumes: []corev1.Volume{
			{Name: "cache", EmptyDir: &corev1.EmptyDirVolumeSource{}},
			{Name: "dshm", EmptyDir: &corev1.EmptyDirVolumeSource{Medium: corev1.StorageMediumMemory}},
			{Name: "tmp", EmptyDir: &corev1.EmptyDirVolumeSource{}},
		},
		SecurityContext: hardenedPodSecurityContext(ubuntuNobody, new(ubuntuNobody)),
	}
}

// BuildEngineService returns the Service for the vLLM engine.
func BuildEngineService(model *v1alpha1.Model) *corev1.Service {
	return &corev1.Service{
		Name:      model.EngineName(),
		Namespace: model.Namespace,
		Spec: corev1.ServiceSpec{
			Selector: engineLabels(model),
			Ports: []corev1.ServicePort{
				{
					Name:       "vllm",
					Port:       engineHTTPPort,
					TargetPort: intstr.FromInt32(engineHTTPPort),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
}
