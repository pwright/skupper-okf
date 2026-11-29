---
type: Index
title: Skupper architecture graphs
status: generated
reviewed: false
confidence: draft
generated_by: codex
source_paths:
- human/skupper-docs/input/refdog/concepts/site.md
- generated/concepts/site-controller.md
- generated/concepts/inter-site-link.md
tags:
- skupper
- architecture
---

# Skupper architecture graphs

Three focused Relations graph views, each with fewer than 20 visible nodes:

- [[generated/architecture/service-connectivity.base|Service connectivity]] — 8 concepts: client, listener, routing key, connector, workload, site, router, and link.
- [[generated/architecture/kubernetes-reconciliation.base|Kubernetes reconciliation]] — 8 concepts: watched resources, bindings, desired configuration, and live router updates.
- [[generated/architecture/site-linking-security.base|Site linking and security]] — 7 concepts: incoming access, platform exposure, TLS credentials, and token redemption.

Open a base in Obsidian with the **Bases** core plugin and **Bases Relations Graph** community plugin enabled. Both are already enabled in this local vault configuration.

These are concept maps, not deployment diagrams or packet traces. An arrow describes the labelled relationship; routing keys identify matches rather than carrying traffic. Site and router nodes represent types, not individual instances. The reconciliation graph covers Kubernetes; local-system controllers have a different configuration path.

## How the graphs stay small

Each base explicitly selects its concept files and its own relationship notes. Ordinary outgoing links and evidence links do not become graph edges. Relationship notes are hidden nodes; their `subjects`, `relations`, and `objects` properties produce labelled edges, following the demo vault pattern. Adding an unrelated note to the vault does not expand these graphs.

The `relations/` subfolders hold draft assertions with evidence links and source paths. Existing concept notes are reused; `nodes/` fills four missing roles. These generated assertions have not been promoted to reviewed knowledge.

To extend a graph, add the entity path to its base filter and an evidence-bearing relationship note with the matching `architecture_scope`. Keep its visible entity count below 20.

