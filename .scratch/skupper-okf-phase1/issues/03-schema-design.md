<!-- wayfinder:grilling -->
Type: grilling
Status: resolved
Assigned: claude

# Schema Entity and Relationship Design

## Question

What are the exact LinkML entity definitions and relationship slots needed to represent the Connector/Listener traceability chain? The existing `sources/linkml/skupper-user-config.yaml` already defines Connector, Listener, Site, and related types. This ticket extends it with the analysis-layer entities.

Decide:

1. **New entity definitions**: For each of Intent, Capability, ImplementationMechanism, Function, ConfigurationEntity, Evidence — what are the required slots? What are the optional slots? What are their ranges and cardinalities?

2. **Relationship slots**: Which entities link to which? The traceability chain runs: Intent → Capability → Resource → ImplementationMechanism → Function → ConfigurationEntity → Evidence. What are the slot names, directions, and multiplicities? (e.g. does Intent have a `satisfiedBy` multivalued slot pointing to Capability, or does Capability have a `satisfies` slot pointing to Intent?)

3. **Provenance**: Each extracted entity needs provenance. Should provenance be a mixin class (applied to all extracted entities) or a separate nested type? What are the required provenance fields: `repository`, `gitCommit`, `filePath`, `sourceLine`, `extractionMethod`, `classification` (extracted/inferred/curated)?

4. **ResourceProperty**: Does the vertical slice need a separate `ResourceProperty` entity, or are Connector and Listener spec fields captured as slots directly on the existing Connector/Listener classes?

5. **Platform variant**: The traceability chain branches at application: kube (AMQP mgmt) vs non-kube (skrouterd.json). How is this represented — a `platform` slot on ImplementationMechanism, a subclass, or a separate entity?

The answer should be expressed as a concrete LinkML schema fragment (YAML) ready to be merged into `sources/linkml/skupper-user-config.yaml`. It does not need to be complete — just the minimum to represent the vertical slice trace.

## Answer

**Schema fragment**: `.scratch/skupper-okf-phase1/assets/schema-fragment.yaml`

**Decisions:**

1. **Relationship direction**: Forward only. Parent holds references to children. `Intent.satisfied_by → [Capability]`, `Capability.realized_by → [Resource]`, `Capability.implemented_by → [ImplementationMechanism]`, `ImplementationMechanism.entry_point → Function`, `ImplementationMechanism.produces_config → [ConfigurationEntity]`. Backward (inverse) slots deferred to a later phase.

2. **Relationship slots**: Chain is: `Intent.satisfied_by` → `Capability.realized_by` → `Resource`; `Capability.implemented_by` → `ImplementationMechanism.entry_point` → `Function`; `ImplementationMechanism.produces_config` → `ConfigurationEntity`. All multivalued slots use `inlined_as_list: true`.

3. **Provenance**: Nested sub-object (`Provenance` class, not a mixin). Fields: `repository` (required), `git_commit` (optional), `file_path` (required), `source_line` (integer, optional), `extraction_method` (ExtractionMethod enum, required). Provenance is optional on Intent and Capability (curated entities), required on Resource, ImplementationMechanism, Function, ConfigurationEntity.

4. **ResourceProperty**: Skipped for Phase 1. Resources are captured at the type level (the `Connector`/`Listener` Go type as a whole), not field by field.

5. **Platform variant**: `platform` slot on `ImplementationMechanism` using the existing `Platform` enum. Two mechanism instances per capability (kube + non-kube), each tagged with their platform.

**New enum**: `ExtractionMethod` — `extracted` / `inferred` / `curated`.

**New classes**: `Provenance`, `SkupperModel` (root container, no `tree_root`), `Intent`, `Capability`, `Resource`, `ImplementationMechanism`, `Function`, `ConfigurationEntity`.

**Evidence dropped**: Not needed for the vertical slice — provenance on each entity serves the same purpose for Phase 1.
