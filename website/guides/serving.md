---
title: Serving a Model
---

# Serving a Model

Start with the [CPU example](https://github.com/thalamus-ai/provider-native/blob/@@DOCS_VERSION@@/examples/model-smollm2-cpu.yaml)
and save it as `model.yaml`. It contains a `ModelArtifact` for the weights and a
`Model` that serves them. Follow [Getting Started](/getting-started) for installation
and gateway setup.

For engine arguments, environment variables, volumes, and GPUs, follow
[Engine Configuration](/guides/engine-configuration).

## Model weights

Set `ModelArtifact.spec.base` to the weights you want to serve:

| Source | Format |
| --- | --- |
| Hugging Face | `hf://<org>/<repo>` |
| ModelPack in a container registry | `modelpack://<registry>/<path>[:tag][@digest]` |
| S3 | `s3://<endpoint>/<bucket>/<prefix>?region=<region>` |

Keep the artifact and Model in the same namespace. Set
`Model.spec.artifactRef.name` to the artifact's name.

## Downloads

### Persistent storage

By default, each engine pod downloads weights to its own `emptyDir` before
starting. Set `ModelArtifact.spec.volume.claimName` to an existing persistent
volume claim in the artifact's namespace to reuse downloaded weights. A separate
Job downloads them before engine pods start. See the
[complete example](https://github.com/thalamus-ai/provider-native/blob/@@DOCS_VERSION@@/examples/model-smollm2-cpu-prefetch.yaml).

### Hugging Face authentication

For restricted repositories, set the `HF_TOKEN` environment variable in the
engine container. The download init containers for default pod-local downloads
inherit the engine's environment. Prefetch Jobs do not, so use the default
pod-local download for repositories that require a token. See
[Environment variables](/guides/engine-configuration#environment-variables)
for an example.

## Client names

By default, clients use the artifact's base address with `hf://` or `modelpack://`
removed. Setting `Model.spec.aliases` replaces that default. For example,
`[assistant]` exposes only `assistant` in requests and `/v1/models`.

## Draft models

Set `ModelArtifact.spec.draft` to a smaller model that can propose tokens for
the serving model. Choose a pair supported by your vLLM version. The operator
configures the draft model path. Set the remaining speculative-decoding options
in the engine's `args`.

The [complete draft example](https://github.com/thalamus-ai/provider-native/blob/@@DOCS_VERSION@@/examples/model-smollm2-360m-spec-cpu.yaml)
pairs SmolLM2-360M with SmolLM2-135M using vLLM v0.33.0 and `--spec-tokens=4`.

## Deployment

Apply your manifest and wait until the Model can serve requests. Use the Model's
name from your manifest in the wait command:

```bash
kubectl apply -f model.yaml
kubectl wait model/smollm2-135m --namespace thalamus \
  --for=condition=Ready --timeout=600s
```

## Model lifecycle

### Scaling

Set `Model.spec.replicas` to the number of engine pods you want. The default is 1.
Setting it to 0 stops serving and retains the artifact. The Model still prevents
artifact deletion.

### Weight upgrades

`Model.spec.artifactRef` and `ModelArtifact.spec` cannot be changed. To upgrade
weights or change their storage, deploy a replacement alongside the current
Model and transfer its client alias:

1. Create a new artifact and a Model that uses it. Leave out the shared alias.
   Wait for the new Model to become Ready.
2. Add the alias to the new Model. Keep it on the old Model until the gateway
   accepts the new Model's updated HTTPRoute.
3. Remove the alias from the old Model. Confirm that requests reach the new Model.
4. Delete the old Model and artifact after existing requests finish.

While both Models have the alias, the older HTTPRoute takes priority, so traffic
stays on the old Model until you remove its alias.

### Deletion

Deleting a Model retains its artifact. Delete every Model that uses an artifact
before deleting that artifact.

## Troubleshooting

First check whether Thalamus successfully processed the latest version of your
Model:

```bash
kubectl get model/<name> --namespace thalamus
kubectl describe model/<name> --namespace thalamus
```

If `SYNCED` is `False`, read the `Synced` condition's message first. It contains
the error that prevented reconciliation. Fix this before debugging individual
workloads. A Model can remain `Ready=True` from an earlier reconciliation, so
check `Synced` when a recent change fails or does not take effect.

If `SYNCED` is `True` but the Model is not Ready, reconciliation succeeded but
the Model cannot serve traffic yet. Read the `Ready` condition's message, then
check pod events and container logs for the resource it names. For persistent
download failures, inspect the Job named `<artifact-name>-download`.
