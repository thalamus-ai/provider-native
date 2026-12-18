# CAP-18: Native provider

> **Status:** Draft for review. Native-provider delivery is a confirmed need. Specific model coverage, compatibility guarantees, and maintenance commitments remain undefined.

## Purpose and scope

Thalamus supplies its own provider and serving stack so operators can offer inference without obtaining an external provider. This applies to scenarios 1-4. Each site operates its own deployment.

## Responsibilities

- Thalamus team: Delivers, tests, and maintains the native-provider integration and its supported stack.
- Service operator: Installs and operates the provider.
- Model maintainer: Deploys and manages models through it.
- Platform operator: Supplies required infrastructure and platform services.

## Product requirements

- Thalamus must supply the native provider without requiring an external serving provider.
- It must integrate with the common management and inference service under [CAP-14](CAP14_provider_extensibility.md).
- Model support follows [CAP-02's OpenAI-compatible REST API scope](CAP02_consistent_inference_access.md#scope-and-product-boundaries), subject to the native provider's documented model coverage, capabilities, and limitations. This interface-based scope does not establish validated support for specific models; that coverage remains undefined.
- CAP-13 covers installation and disconnected operation. Upstream projects remain responsible for their engines and serving components. Thalamus is responsible for integrating them into the native provider.

**Sources:** [Product provider responsibility](thalamus_product.md#relationship-to-inference-engines-and-serving-platforms), [product boundary](thalamus_product.md#what-thalamus-provides), and [provider-strategy analysis](../../maks_explore_prime/obsidian/10%20Architecture/Serving%20provider%20strategy.md).
