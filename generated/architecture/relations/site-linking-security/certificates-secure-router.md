---
type: ArchitectureRelation
title: provides TLS credentials for
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- generated/concepts/certificate-manager.md
tags:
- skupper
- architecture
architecture_scope: site-linking-security
subjects:
- '[[generated/concepts/certificate-manager]]'
relations:
- provides TLS credentials for
objects:
- '[[generated/architecture/nodes/Skupper router]]'
---

# provides TLS credentials for

The certificate manager reconciles certificate material into Kubernetes Secrets used by router ports and links.

## Evidence

- [[generated/concepts/certificate-manager]]
