// SPDX-FileCopyrightText: Copyright Contributors to the Thalamus project
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"

	"github.com/thalamus-ai/provider-native/api/v1alpha1"
	"github.com/thalamus-ai/provider-native/internal/operator/testutil"
)

func TestBuildArtifactDownloadJob(t *testing.T) {
	model, artifact := testutil.Fixture("tiny-llm", "default").Build()
	artifact.Spec.Volume = &v1alpha1.ModelArtifactVolume{ClaimName: "model-data"}

	job := BuildArtifactDownloadJob(artifact, artifact.DownloadJobName())
	podSpec := job.Spec.Template.Spec

	if job.Name != artifact.DownloadJobName() || job.Namespace != model.Namespace {
		t.Errorf("job identity:\ngot:  %s/%s\nwant: %s/%s",
			job.Namespace, job.Name, model.Namespace, artifact.DownloadJobName())
	}
	if podSpec.RestartPolicy != corev1.RestartPolicyOnFailure {
		t.Errorf("RestartPolicy:\ngot:  %q\nwant: OnFailure", podSpec.RestartPolicy)
	}

	// The pod must run non-root with fsGroup for PVC write access.
	checkHardenedPodSecurityContext(t, podSpec.SecurityContext, distrolessNobody, new(distrolessNobody))

	c := podSpec.Containers[0]

	// The read-only root needs writable cache env and scratch mounts.
	gotEnv := map[string]string{}
	for _, e := range c.Env {
		gotEnv[e.Name] = e.Value
	}
	for name, want := range map[string]string{
		"HOME":           "/cache",
		"HF_HOME":        "/cache/huggingface",
		"XDG_CACHE_HOME": "/cache",
	} {
		if gotEnv[name] != want {
			t.Errorf("env %q:\ngot:  %q\nwant: %q", name, gotEnv[name], want)
		}
	}
	mounts := map[string]string{}
	for _, m := range c.VolumeMounts {
		mounts[m.Name] = m.MountPath
	}
	for name, path := range map[string]string{"model": "/models", "model-download-cache": "/cache", "tmp": "/tmp"} {
		if mounts[name] != path {
			t.Errorf("mount %q:\ngot:  %q\nwant: %q", name, mounts[name], path)
		}
	}
	vols := map[string]bool{}
	for _, v := range podSpec.Volumes {
		vols[v.Name] = true
	}
	for _, name := range []string{"model", "model-download-cache", "tmp"} {
		if !vols[name] {
			t.Errorf("missing volume %q", name)
		}
	}
	if podSpec.Volumes[0].PersistentVolumeClaim == nil ||
		podSpec.Volumes[0].PersistentVolumeClaim.ClaimName != "model-data" {
		t.Errorf("model volume:\ngot:  %+v\nwant: PVC model-data", podSpec.Volumes[0])
	}
}

func TestBuildArtifactDownloadJob_DraftContainerIsHardened(t *testing.T) {
	_, artifact := testutil.Fixture("tiny-llm", "default").
		Draft("hf://arnir0/Tiny-Draft").Build()
	artifact.Spec.Volume = &v1alpha1.ModelArtifactVolume{ClaimName: "model-data"}

	job := BuildArtifactDownloadJob(artifact, artifact.DownloadJobName())
	containers := job.Spec.Template.Spec.Containers
	if len(containers) != 2 {
		t.Fatalf("containers:\ngot:  %d\nwant: 2", len(containers))
	}

	for _, c := range containers {
		checkHardenedContainerSecurityContext(t, c.Name, c.SecurityContext, distrolessNobody)
	}
}

func TestBuildArtifactDownloadJob_SeparateCacheVolumesPerContainer(t *testing.T) {
	_, artifact := testutil.Fixture("tiny-llm", "default").
		Draft("hf://arnir0/Tiny-Draft").Build()
	artifact.Spec.Volume = &v1alpha1.ModelArtifactVolume{ClaimName: "model-data"}

	job := BuildArtifactDownloadJob(artifact, artifact.DownloadJobName())
	podSpec := job.Spec.Template.Spec

	vols := map[string]corev1.Volume{}
	for _, v := range podSpec.Volumes {
		vols[v.Name] = v
	}

	wantCacheVolumes := map[string]string{
		"model-download":       "model-download-cache",
		"model-download-draft": "model-download-draft-cache",
	}
	seen := map[string]string{}
	for _, c := range podSpec.Containers {
		mounts := map[string]string{}
		for _, m := range c.VolumeMounts {
			mounts[m.Name] = m.MountPath
		}
		name := wantCacheVolumes[c.Name]
		if name == "" {
			t.Errorf("unexpected download container %q", c.Name)
			continue
		}
		if mounts[name] != "/cache" {
			t.Errorf("container %q missing private /cache mount: %v", c.Name, c.VolumeMounts)
		}
		if prev, dup := seen[name]; dup {
			t.Errorf("cache volume %q is shared by %q and %q", name, prev, c.Name)
		}
		seen[name] = c.Name
		if v, ok := vols[name]; !ok || v.EmptyDir == nil {
			t.Errorf("container %q cache volume %q missing or not emptyDir", c.Name, name)
		}
	}
}

func TestBuildEngineDeployment_MixedProtocols(t *testing.T) {
	model, artifact := testutil.Fixture("tiny-llm", "default").
		Base("modelpack://ghcr.io/modelpack/tiny-qwen:latest").
		Draft("hf://arnir0/Tiny-Draft").Build()

	dep, err := BuildEngineDeployment(model, artifact)
	if err != nil {
		t.Fatalf("BuildEngineDeployment: %v", err)
	}
	init := dep.Spec.Template.Spec.InitContainers
	if len(init) != 2 {
		t.Fatalf("init containers:\ngot:  %d\nwant: 2", len(init))
	}

	// Base and draft resolve their protocols independently.
	base, draft := init[0], init[1]
	if base.Image != modelPackImage {
		t.Errorf("base container image:\ngot:  %q\nwant: %q", base.Image, modelPackImage)
	}
	if !slices.Contains(base.Args, "ghcr.io/modelpack/tiny-qwen:latest") {
		t.Errorf("base container args:\ngot:  %v", base.Args)
	}
	if draft.Image != modelDownloadImage {
		t.Errorf("draft container image:\ngot:  %q\nwant: %q", draft.Image, modelDownloadImage)
	}
	if !slices.Contains(draft.Args, "arnir0/Tiny-Draft") {
		t.Errorf("draft container args:\ngot:  %v", draft.Args)
	}
}
