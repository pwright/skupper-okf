---
type: Concept
title: Router ConfigMap
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- generated/concepts/site-controller.md
- generated/concepts/kube-adaptor.md
- generated/concepts/router-bindings.md
tags:
- skupper
- architecture
---

# Router ConfigMap

On Kubernetes, the site controller writes desired router configuration to the skupper-router ConfigMap. Router bindings supply the bridge configuration. The kube-adaptor watches the ConfigMap and reconciles the live router.

## Evidence

- [[generated/concepts/site-controller]]
- [[generated/concepts/kube-adaptor]]
- [[generated/concepts/router-bindings]]
