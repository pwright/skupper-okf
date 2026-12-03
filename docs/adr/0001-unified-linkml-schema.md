# Extend the existing LinkML schema rather than create a separate one

The existing `sources/linkml/skupper-user-config.yaml` models the Skupper user configuration surface (Sites, Connectors, Listeners). We chose to extend it upward to include Intent, Capability, ImplementationMechanism, and Evidence, and downward to include SourceFile, Function, and ConfigurationEntity — rather than maintaining a separate schema for the analysis model.

## Considered Options

**Unified schema**: single file, single namespace, cross-entity relationships expressible as direct LinkML slot references without cross-schema imports.

**Separate schema**: `skupper-user-config.yaml` stays stable; a new `skupper-traceability.yaml` references it. Clean separation of user-config concerns from analysis concerns.

We chose unified because the traceability model's value is precisely the connections between user-facing resources and implementation entities. Those cross-level relationships are easiest to express and validate in a single schema. The cost is that the schema spans two conceptually different concerns; reviewers should expect to see resource types alongside analysis types in the same file.
