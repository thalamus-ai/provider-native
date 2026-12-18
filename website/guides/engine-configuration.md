---
title: Engine Configuration
---

# Engine Configuration

Use `Model.spec.serving.engine` to configure the inference engine pod. It is a
Kubernetes `PodSpec` that the operator merges with its defaults. Some fields are
operator-managed. Start with a Model from [Serving a Model](/guides/serving), then
add the PodSpec fragments below to `Model.spec.serving.engine`.

## Pod settings

Fields you omit keep their default values. Containers, environment variables,
and volumes match by name. Use a container named `engine` to change the main
container.

See the [Model API reference](/reference/model-crd-api#servingspec)
for available pod settings.

## vLLM arguments

Set vLLM options in the engine container's `args`. Don't set a positional model
argument or the flags `--model`, `--host`, `--port`, or `--served-model-name`.
The operator manages them. For draft model options and client names, see
[Draft models](/guides/serving#draft-models) and
[Client names](/guides/serving#client-names).

```yaml
containers:
  - name: engine
    image: docker.io/vllm/vllm-openai-cpu:v0.27.0
    args:
      - --max-model-len=512
      - --max-num-seqs=1
      - --enforce-eager
```

## Environment variables

Set environment variables in the engine container's `env`. Entries with the same
name override the operator's defaults. New names are added.

The download init containers inherit the engine's environment. Prefetch Jobs do
not. See [Hugging Face authentication](/guides/serving#hugging-face-authentication)
and [Persistent storage](/guides/serving#persistent-storage).

This example passes a Hugging Face token from a Secret:

```yaml
containers:
  - name: engine
    image: docker.io/vllm/vllm-openai-cpu:v0.27.0
    env:
      - name: HF_TOKEN
        valueFrom:
          secretKeyRef:
            name: hf-token
            key: HF_TOKEN
```

## Volumes

Set a volume with the same name in `spec.serving.engine.volumes` to override its
defaults. The operator keeps the existing mount, so you don't need to update
`volumeMounts`.

The engine pod has these default volumes:

| Name | Mount path | Default source |
| --- | --- | --- |
| `cache` | `/cache` | `emptyDir` |
| `dshm` | `/dev/shm` | memory-backed `emptyDir` |
| `tmp` | `/tmp` | `emptyDir` |

The operator also adds a `model` volume at `/models` for the weights. The
`model` volume name is operator-managed and therefore reserved. Configure weight
storage through [ModelArtifact.spec.volume](/guides/serving#persistent-storage).

For example, give the memory-backed `dshm` volume a size limit:

```yaml
volumes:
  - name: dshm
    emptyDir:
      medium: Memory
      sizeLimit: 2Gi
```

## GPUs

Install your vendor's drivers and Kubernetes device plugin, such as the
[NVIDIA GPU Operator](https://docs.nvidia.com/datacenter/cloud-native/gpu-operator/latest/).
Set the `nvidia.com/gpu` request and limit to the number of GPUs per engine
pod. Then set `--tensor-parallel-size`, `--pipeline-parallel-size`, or both in
`args` so their product matches that number. vLLM defaults both to 1.

For a complete example, see the
[Qwen GPU example](https://github.com/thalamus-ai/provider-native/blob/@@DOCS_VERSION@@/examples/model-qwen3-6-27b-gpu.yaml).
A minimal two-GPU configuration is:

```yaml
containers:
  - name: engine
    image: docker.io/vllm/vllm-openai:v0.27.0
    args:
      - --tensor-parallel-size=2
    resources:
      requests:
        nvidia.com/gpu: 2
      limits:
        nvidia.com/gpu: 2
```
