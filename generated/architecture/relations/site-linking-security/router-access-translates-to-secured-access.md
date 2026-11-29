---
type: ArchitectureRelation
title: is exposed through
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- generated/concepts/secured-access.md
tags:
- skupper
- architecture
architecture_scope: site-linking-security
subjects:
- '[[generated/architecture/nodes/RouterAccess]]'
relations:
- is exposed through
objects:
- '[[generated/concepts/secured-access]]'
---

# is exposed through

The controller translates RouterAccess into SecuredAccess, which reconciles platform-specific exposure resources.

## Evidence

- [[generated/concepts/secured-access]]
