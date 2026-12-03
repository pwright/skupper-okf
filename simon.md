# Project: Skupper Intent-to-Implementation Explorer

## Objective

Create an interactive software comprehension environment for Skupper V2 using Glamorous Toolkit (GT) and the principles of Moldable Development.

The project is inspired by Simon Wardley's work on information compression and Tudor Girba's work on contextual software comprehension.

The objective is to enable a technically competent person to understand Skupper without having to read its entire source code.

The primary navigation mechanism must be **intent**, not source code structure.

## Principles

- Generate representations deterministically from the software wherever possible.
- Use AI to develop extraction and comprehension tools, not as a required component of their execution.
- Preserve traceability between representations and source code.
- Separate extracted facts from inferred relationships and manually defined intent.
- Provide different representations for different comprehension tasks.
- Enable navigation between abstraction levels.
- Prefer existing open-source analysis tools to new implementations.
- Treat visualisations as executable queries against a structured model.
- Support both human and machine consumption of the extracted information.

## Source

Use the Skupper V2 source code:

https://github.com/skupperproject/skupper

Analyse the actual repository. Do not rely on assumed architecture, historical knowledge or Skupper V1 behaviour.

Where relevant, also examine:

- Declarative resource definitions
- CLI implementations
- Configuration structures
- Tests
- Example deployments
- Documentation
- Router configuration generation
- Platform-specific implementations

## Conceptual model

Model the system using the following abstraction levels.

| Level | Concept | Example |
|---|---|---|
| 1 | User intent | Make a service available in another location |
| 2 | Capability | Application connectivity |
| 3 | Operation | Create a connector |
| 4 | Declarative representation | Connector resource |
| 5 | Implementation mechanism | Resource processing and configuration generation |
| 6 | Implementation entity | Go type, interface, method or function |
| 7 | Runtime representation | Router configuration entity |
| 8 | Runtime effect | Traffic becomes available through a listener |
| 9 | Evidence | Source code, test or observed configuration |

These levels are an initial hypothesis. Refine them after examining the codebase.

Do not force every intent through every level. Support multiple implementation paths and relationships.

## Intent model

Develop an explicit model of what users want to achieve with Skupper.

Start with these candidate intents:

- Create an application network.
- Connect application environments.
- Make a service available to remote clients.
- Consume a service hosted in another environment.
- Establish connectivity across network boundaries.
- Control which services are accessible.
- Establish trust between sites.
- Observe application connectivity.
- Diagnose connectivity problems.
- Remove connectivity.

Represent intent independently of commands, platforms and implementation mechanisms.

Use Jobs to Be Done principles where useful.

For each intent, model:

- Actor
- Context
- Desired outcome
- Preconditions
- Constraints
- Success criteria
- Capabilities
- Alternative implementation mechanisms
- Observable results
- Supporting evidence

Intent is semantic information. It cannot necessarily be extracted deterministically from source code. Maintain an explicit, reviewable intent model and connect it to extracted implementation facts.

## Knowledge model

Use LinkML to define a machine-readable schema.

Include entities such as:

- Actor
- Intent
- Capability
- Operation
- Resource
- ResourceProperty
- Platform
- ImplementationMechanism
- Package
- SourceFile
- Type
- Interface
- Function
- Method
- ConfigurationEntity
- RuntimeComponent
- RuntimeEffect
- Constraint
- Test
- Evidence

Support typed relationships such as:

- satisfies
- requires
- enables
- implements
- declares
- configures
- transforms
- validates
- invokes
- reconciles
- produces
- consumes
- dependsOn
- constrains
- verifies

Define relationship semantics and direction explicitly.

Each extracted entity or relationship must have provenance where applicable:

- Repository
- Git commit
- File path
- Source location
- Extraction method
- Build context
- Evidence reference
- Classification: extracted, inferred or curated

Support unresolved relationships. Do not fabricate connections to complete the model.

## Deterministic extraction

Use existing Go analysis facilities where possible:

- go/ast
- go/parser
- go/types
- go/packages
- golang.org/x/tools/go/ssa
- Go call graph analysis
- go list

Investigate existing open-source extractors before implementing new ones.

Extract:

- Packages and dependencies
- Type definitions
- Interface implementations
- Function and method definitions
- Function calls
- Resource definitions and properties
- Configuration structures
- Configuration generation paths
- Platform-specific implementations
- Validation and error-handling paths
- Test relationships

Account for build tags, generated code, interfaces and dynamic dispatch.

Do not present a static call graph as a complete description of runtime behaviour.

Produce deterministic JSON conforming to the LinkML schema.

Use stable identifiers and reproducible ordering.

## Intent-to-implementation mapping

Develop a mechanism that connects curated intents to extracted implementation entities.

For example, investigate the intent:

“Make a service hosted in one site accessible to clients in another site.”

Determine:

1. Which capabilities satisfy the intent.
2. Which resources represent the required configuration.
3. Which properties determine behaviour.
4. Which implementation mechanisms process those resources.
5. Which functions and methods implement the mechanisms.
6. Which router configuration entities are generated.
7. Which runtime components consume that configuration.
8. Which tests provide evidence of the resulting behaviour.

Support alternative paths for Kubernetes, Podman, Linux and other platforms that are actually supported by the selected source revision.

Model shared implementation and platform-specific behaviour separately.

Distinguish between:

- Intended behaviour
- Declared configuration
- Actual implementation
- Expected runtime behaviour
- Observed runtime behaviour

## Glamorous Toolkit implementation

Build a reusable GT package that imports the structured model and provides custom domain objects.

Do not limit the implementation to displaying JSON dictionaries.

Create domain objects with meaningful relationships, custom inspectors, actions and views.

Use GT facilities such as:

- Phlow custom views
- Mondrian graph visualisations
- Inspector
- Lepiter
- Executable examples
- Bloc, where necessary

Provide an initial entry point that displays available user intents.

Selecting an intent must open an inspector with relevant capabilities, implementation paths, configuration, tests and evidence.

Support navigation in both directions:

- Intent to implementation
- Implementation to intent

Selecting an implementation entity must identify the user intents and capabilities it supports, where those relationships are known.

## Required views

### Intent landscape

Display actors, intents and capabilities.

Do not expose implementation detail until requested.

### Realisation map

Display how a selected intent is realised through resources, mechanisms and implementation entities.

Support multiple paths rather than assuming a single linear sequence.

### Configuration transformation

Display how declarative resources become runtime configuration.

Show relevant properties, transformations and implementation methods.

### Platform comparison

Display how the same intent is realised on different supported platforms.

Distinguish shared mechanisms from platform-specific mechanisms.

### Responsibility map

Display which implementation entities contribute to each capability.

Identify implementation entities associated with multiple capabilities.

### Constraint map

Display prerequisites, validation rules, security constraints and failure conditions associated with an intent.

### Evidence view

Display the source locations, tests and extracted facts that support a relationship.

Allow navigation to the relevant source code.

### Coverage matrix

Display relationships between intents, capabilities, implementation entities and tests.

Distinguish missing evidence from evidence that a capability is absent.

### Semantic zoom

Provide navigation through the following abstraction levels:

Intent → Capability → Mechanism → Implementation → Source

Semantic zoom means changing the information displayed, not simply magnifying a diagram.

### Generated narrative

Generate concise, deterministic textual explanations from the model.

For example:

“The connector resource specifies a service destination. The following implementation mechanisms process the resource and produce these configuration entities.”

Use structured facts and templates. Do not require an LLM to generate explanations during normal use.

## Executable documentation

Use Lepiter to create a guide to Skupper that incorporates live objects, queries and visualisations.

Structure the guide around user intents rather than package structure.

Include executable examples that demonstrate:

- How an intent relates to declarative resources.
- How resource properties affect implementation.
- How to locate the implementation of a capability.
- How to identify supporting tests.
- How to examine constraints and validation.

The documentation must use the same underlying model as the interactive views.

## Interoperability

Keep the extraction pipeline independent of Glamorous Toolkit.

Support consumption of the model by:

- Command-line tools
- Glamorous Toolkit
- Blockscape
- Documentation generators
- JSON processing tools
- AI coding agents

Provide export mechanisms for:

- JSON
- LinkML instances
- Graph representations
- Blockscape maps
- Markdown reports

GT must not be the only mechanism for querying the model.

## Exclusions

Do not prioritise:

- Version comparisons
- Git churn
- Historical architectural evolution
- Architectural diffs
- Generic code metrics
- Code quality dashboards
- Decorative visualisations
- Exhaustive graphs of all source code

The objective is software comprehension through intent-to-implementation traceability.

## Implementation phases

### Phase 1: Vertical slice

Select one intent:

“Make a service available to a client in another site.”

Inspect the repository and identify the relevant implementation path.

Create:

- A minimal LinkML schema
- A curated intent definition
- A deterministic Go extractor
- A traceability model
- A GT importer
- An intent inspector
- A configuration transformation view
- Source navigation
- Supporting tests

Complete this vertical slice before expanding the model.

### Phase 2: Additional intents

Expand the model to include site creation, connectivity, trust, service exposure and consumption.

Introduce reusable extraction rules and domain objects.

### Phase 3: Multiple platforms

Model alternative platform implementations and common mechanisms.

Add platform-specific views.

### Phase 4: Constraints and evidence

Add validation rules, prerequisites, failure conditions and test evidence.

### Phase 5: Executable documentation

Create Lepiter-based explanations driven by the extracted model.

Add deterministic narrative generation and export facilities.

## Engineering requirements

- Use a justfile for common development tasks.
- Provide a README with installation and usage instructions.
- Minimise dependencies.
- Keep extraction, modelling and visualisation separate.
- Support stdin, file input and stdout where appropriate.
- Send diagnostic logging to stderr.
- Include automated tests and golden tests.
- Validate extracted models against the schema.
- Make extraction reproducible.
- Document known limitations.
- Provide representative generated data so that GT views can be tested independently of extraction.
- Pin or record relevant dependency versions.

## Acceptance criteria

A user must be able to:

1. Start with a statement of intent.
2. Identify the capabilities that satisfy the intent.
3. Inspect the corresponding declarative resources.
4. Navigate to the implementation mechanisms.
5. Inspect configuration transformations.
6. Identify relevant source code and tests.
7. Navigate from implementation entities back to intent.
8. Identify which relationships are extracted, curated or inferred.
9. Regenerate the underlying model after changing the source.
10. Explore the model without requiring an LLM.

## Working method

First inspect the repository and existing analysis tools.

Then produce a short architecture proposal and implement the first vertical slice.

Verify GT APIs against the installed version or current documentation.

Execute and test the implementation wherever the environment permits.

Do not claim that generated GT code works unless it has been executed successfully.

Prefer a small working implementation to an extensive speculative framework.

Where a decision is uncertain, record the alternatives and rationale in the project documentation.

Deliver working software, not just an architecture proposal.