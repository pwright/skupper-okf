---
type: ArchitectureRelation
title: uses routing key
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- generated/concepts/listener.md
- generated/concepts/connector.md
tags:
- skupper
- architecture
architecture_scope: service-connectivity
subjects:
- '[[generated/concepts/listener]]'
- '[[generated/concepts/connector]]'
relations:
- uses routing key
objects:
- '[[generated/concepts/routing-key]]'
---

# uses routing key

Matching listeners and connectors use the same routing key; a key is an identifier, not a transport hop.

## Evidence

- [[generated/concepts/listener]]
- [[generated/concepts/connector]]
