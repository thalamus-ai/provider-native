---
title: Getting Started
---

# Getting Started

Install Thalamus, serve a small model on CPU, and send a chat request through
its OpenAI-compatible gateway.

## Prerequisites

- A Kubernetes cluster with [kubectl](https://kubernetes.io/docs/tasks/tools/)
  access and Helm v3.x.
- Enough CPU and memory for the [CPU example](https://github.com/thalamus-ai/provider-native/blob/@@DOCS_VERSION@@/examples/model-smollm2-cpu.yaml).
  The engine requests 1 CPU and 3 GiB of memory. Its memory limit is 6 GiB.
- Network access to the container registries and Hugging Face for downloads.

This example uses public model weights and needs no Hugging Face token.
See [Engine Configuration](/guides/engine-configuration#gpus) for GPU setup and
[Perses Dashboards](/perses-dashboards) for monitoring.

## 1. Install Thalamus

The chart includes the operator, agentgateway controller, and required CRDs.
If your cluster already has a Gateway or any of these components, follow
[Installation](/guides/installation).

```bash
helm upgrade --install thalamus oci://ghcr.io/thalamus-ai/charts/provider-native \
  --namespace thalamus --create-namespace --wait \
  --version @@CHART_VERSION@@
```

## 2. Create the gateway

Apply the example to create `inference-gateway` with an `api` listener in the
`thalamus` namespace. It uses the operator's default gateway and listener names,
so no Helm value changes are needed.

```bash
kubectl apply -f https://raw.githubusercontent.com/thalamus-ai/provider-native/@@DOCS_VERSION@@/examples/gateway.yaml
kubectl wait gateway/inference-gateway --namespace thalamus \
  --for=condition=Programmed=True --timeout=120s
```

## 3. Deploy the model

The example creates a `ModelArtifact` for the weights and a `Model` for serving
them.

```bash
kubectl apply -f https://raw.githubusercontent.com/thalamus-ai/provider-native/@@DOCS_VERSION@@/examples/model-smollm2-cpu.yaml
kubectl wait model/smollm2-135m --namespace thalamus \
  --for=condition=Ready --timeout=600s
```

If the wait command times out, follow
[Troubleshooting](/guides/serving#troubleshooting).

## 4. Send a request

The example gateway uses `ClusterIP`. Keep this command running in a separate
terminal:

```bash
kubectl port-forward svc/inference-gateway 8080:80 --namespace thalamus
```

List the available models, then send a chat request:

```bash
curl http://localhost:8080/v1/models
curl http://localhost:8080/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "HuggingFaceTB/SmolLM2-135M-Instruct",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

## Next steps

- Configure downloads, draft models, and model names with [Serving a Model](/guides/serving).
- Customize engine settings with [Engine Configuration](/guides/engine-configuration).
- Set up authentication and rate limits with [Gateway Integrations](/gateway-integrations).
- Remove Thalamus with [Installation](/guides/installation#uninstall).
