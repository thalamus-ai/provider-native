---
title: Thalamus Native Provider
---

# Thalamus Native Provider

[Thalamus](https://thalamus-ai.github.io/thalamus/) is a sovereign,
vendor-neutral, Kubernetes-native inference service with pluggable
inference runtimes.

This site documents **native provider and runtime**. It is recommended
to get familiar with Thalamus abstractions and concepts on
[Core Architecture pages](https://thalamus-ai.github.io/thalamus/docs/thalamus/architecture)
before diving deep into the native implementation.

As any other inference runtime, native runtime can be used **standalone**.
It serves models on **vLLM** (inference engine) and **llm-d** (inference router)
behind the **Gateway API inference extension**, with **agentgateway** as the data
plane. It ships an operator, the native `Model` and `ModelArtifact` APIs,
and a Helm chart.

![High-level architecture](./concepts/img/high-level-architecture.png)

- [Getting Started](/getting-started): install the chart and serve a model on CPU, using native provider standalone.
- [Architecture](/concepts/architecture): understand implementation-specific details
- [Native API Reference](/reference/model-crd-api): `Model` and `ModelArtifact`
- [Native Releases](/releases/v0.3.0)
- [Community](https://thalamus-ai.github.io/thalamus/community/)
