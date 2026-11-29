---
type: ArchitectureRelation
title: watches
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- generated/concepts/kube-adaptor.md
tags:
- skupper
- architecture
architecture_scope: kubernetes-reconciliation
subjects:
- '[[generated/concepts/kube-adaptor]]'
relations:
- watches
objects:
- '[[generated/architecture/nodes/Router ConfigMap]]'
---

# watches

The adaptor watches the desired configuration stored in Kubernetes.

## Evidence

- [[generated/concepts/kube-adaptor]]
