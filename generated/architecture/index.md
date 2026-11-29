---
title: Architecture
status: generated
reviewed: false
---

# Architecture

## Interactive architecture graphs

Start with these small Obsidian Relations graph views. Each arrow names an
architectural relationship, and each node opens its underlying concept note.

- [[generated/architecture/service-connectivity.base|Service connectivity]] — How clients reach workloads through listeners, matching routing keys, connectors, and linked routers. **8 concepts.**
- [[generated/architecture/kubernetes-reconciliation.base|Kubernetes reconciliation]] — How the site controller turns resource definitions into router configuration, and how the kube-adaptor applies it. **8 concepts.**
- [[generated/architecture/site-linking-security.base|Site linking and security]] — How incoming router access, platform exposure, certificates, and token redemption enable secure links. **7 concepts.**

These graphs show concept types rather than individual deployments. Open them in
Obsidian with Bases and Bases Relations Graph enabled. See the
[[generated/architecture/README|graph guide]] for scope, evidence, and editing notes.

## Diagrams

- [Skupper Combined Architecture](https://pwright.github.io/skupper-okf/generated/architecture/skupper-combined.html)
- [Skupper Network Observer Architecture](https://pwright.github.io/skupper-okf/generated/architecture/skupper-network-observer.html)

## Patterns

- [Boundaryless Information Flow](boundaryless-information-flow.md)
- [Hybrid Cloud Elasticity](hybrid-cloud-elasticity.md)
- [Independent Service Placement](independent-service-placement.md)
- [Integration Layer](integration-layer.md)
- [Legacy Modernization](legacy-modernization.md)
- [Resilient Service Instances](resilient-service-instances.md)
- [Service Virtualization](service-virtualization.md)
- [TOGAF Overview](togaf-overview.md)
