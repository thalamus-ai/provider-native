---
title: Installation
---

# Installation

Follow [Getting Started](/getting-started) to deploy Thalamus for the first time.
Use this page to install into an existing cluster, configure the gateway, or
uninstall Thalamus.

## Bundled components

The chart enables the Thalamus operator, agentgateway controller, and required
CRDs by default. Disable a component only when your cluster already provides it:

| Component | Flag |
| --- | --- |
| Gateway API CRDs | `--set gateway-api.enabled=false` |
| Gateway API inference extension CRDs | `--set gateway-api-inference-extension.enabled=false` |
| agentgateway CRDs | `--set agentgateway-crds.enabled=false` |
| agentgateway controller | `--set agentgateway.enabled=false` |

Use this command if your cluster already provides Gateway API CRDs:

```bash
helm upgrade --install thalamus oci://ghcr.io/thalamus-ai/charts/provider-native \
  --namespace thalamus --create-namespace --wait \
  --version @@CHART_VERSION@@ \
  --set gateway-api.enabled=false
```

If you install agentgateway separately, set
`agentgateway.inferenceExtension.enabled=true` in that release. The Thalamus
chart only configures the controller it installs.

## Gateway configuration

Use an existing Gateway or create one in the same namespace as the Models.
Its HTTP listener must accept their HTTPRoutes. Set `gateway.name` to the
Gateway name and `gateway.listener` to the listener name in your Helm values:

```yaml
gateway:
  name: existing-gateway
  listener: existing-http-listener
```

The defaults are `inference-gateway` and `api`. To create a Gateway, follow
[Getting Started](/getting-started#_2-create-the-gateway).

For external access, set `spec.service.spec.type: LoadBalancer` in the
[example's AgentgatewayParameters](https://github.com/thalamus-ai/provider-native/blob/@@DOCS_VERSION@@/examples/gateway.yaml).

## Uninstall

```bash
helm uninstall thalamus --namespace thalamus
```

Uninstalling removes the Thalamus CRDs and **all Models and ModelArtifacts across
the cluster**. Their engine and router workloads are also removed.

If you installed CRDs through the bundled Gateway API, inference extension, or
agentgateway dependencies, uninstalling also removes those CRDs and **all
resources using them across the cluster**. This deletes any Gateways, HTTPRoutes,
InferencePools, and agentgateway resources that use the removed CRDs.

If you installed Gateway API CRDs separately and disabled their bundled
dependency, the Gateway remains after uninstall. Delete it separately if it is
no longer needed.

The `pre-delete` hook cleans up Models and ModelArtifacts in the release namespace.
If you disable cleanup or use `--no-hooks`, delete the Models and ModelArtifacts
before uninstalling. The operator must finish their cleanup before it is removed:

```bash
kubectl delete models,modelartifacts --all --namespace thalamus --wait
```
