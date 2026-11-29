---
type: ArchitectureRelation
title: syncs live configuration to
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
- syncs live configuration to
objects:
- '[[generated/architecture/nodes/Skupper router]]'
---

# syncs live configuration to

The adaptor uses the router management API to reconcile live state.

## Evidence

- [[generated/concepts/kube-adaptor]]
