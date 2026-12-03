# Skupper Intent-to-Implementation Explorer

A knowledge-engineering project that makes the Skupper V2 codebase comprehensible by tracing user intent through capabilities, resources, implementation mechanisms, and runtime effects to supporting evidence.

## Language

### Comprehension model

**Intent**: A goal a user wants to achieve with Skupper, expressed independently of commands, platforms, or implementation mechanisms.
_Avoid_: Use case, scenario, feature

**Capability**: A named function the system provides that satisfies one or more intents. One level below intent; one level above operation.
_Avoid_: Feature, service, function

**ImplementationMechanism**: The Go code that processes a resource and produces configuration or runtime state. The bridge between declarative representation and runtime effect.
_Avoid_: Controller, handler, processor

**ConfigurationEntity**: A named entity in the router configuration produced by an implementation mechanism (e.g. a TcpEndpoint in BridgeConfig).
_Avoid_: Config item, router object

**RuntimeEffect**: The observable behaviour that results from a configuration entity being applied by the runtime.
_Avoid_: Behaviour, outcome

**Evidence**: Source locations, tests, or extracted facts that confirm a relationship in the traceability model.
_Avoid_: Proof, reference, source

**Traceability chain**: The linked sequence from intent through capabilities, resources, implementation mechanisms, configuration entities, and runtime effects to supporting evidence.
_Avoid_: Intent path, implementation trail

**Vertical slice**: A minimal implementation that traces one intent all the way through every abstraction level to demonstrate the full traceability chain end-to-end.
_Avoid_: Proof of concept, MVP, prototype

**Extraction**: The deterministic process of deriving structured facts from the Skupper source code using static analysis tools.
_Avoid_: Parsing, scraping, analysis

**Provenance**: The metadata attached to an extracted or curated entity recording its origin: repository, git commit, file path, source location, extraction method, and classification.
_Avoid_: Source, origin, metadata

### Classification

**Extracted**: A fact derived deterministically from the source code by the extraction pipeline.

**Inferred**: A fact derived by reasoning across extracted facts (e.g. that two packages are coupled because they share types).

**Curated**: A fact defined manually (e.g. intent definitions, capability names, actor descriptions) because it cannot be derived from source code.

### Skupper domain (as subject)

**Site**: A network location where Skupper is deployed. The unit of connectivity.
_Avoid_: Node, cluster, environment (unless qualifying the platform)

**Connector**: A Skupper resource that exposes a local service so that remote clients (Listeners) can reach it. Declares which process to connect to and under which routing key.
_Avoid_: Exporter, publisher

**Listener**: A Skupper resource that makes a remotely-exposed service accessible to local clients. Pairs with a Connector via routing key.
_Avoid_: Importer, subscriber, consumer

**RoutingKey**: The identifier shared by a Connector and a Listener that pairs them. Traffic flows when both sides declare the same routing key.
_Avoid_: Service name, topic, address (at this level)

**Bindings**: The platform-shared Go struct (`internal/site/Bindings`) that holds in-memory connector and listener state and produces `BridgeConfig` diffs. The same code runs on Kubernetes and non-kube platforms.
_Avoid_: Reconciler (too broad), site bindings

**BridgeConfig**: The router sub-configuration containing the TCP connectors and listeners that Skupper maintains. A subset of `RouterConfig`.
_Avoid_: Bridge, TCP config

**RouterConfig**: The complete configuration consumed by the Skupper router. Generated from all site resources.
_Avoid_: Router config file, skrouterd config

**TcpEndpoint**: The router-level entity that represents one Connector or Listener in `BridgeConfig`. The router-visible form of a resource.
_Avoid_: Router connector, router listener (ambiguous with the resource names)
