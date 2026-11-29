---
type: ArchitectureRelation
title: writes desired state to
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- generated/concepts/site-controller.md
tags:
- skupper
- architecture
architecture_scope: kubernetes-reconciliation
subjects:
- '[[generated/concepts/site-controller]]'
relations:
- writes desired state to
objects:
- '[[generated/architecture/nodes/Router ConfigMap]]'
---

# writes desired state to

The controller writes the desired router configuration into a ConfigMap.

## Evidence

- [[generated/concepts/site-controller]]
