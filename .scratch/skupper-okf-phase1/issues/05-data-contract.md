<!-- wayfinder:grilling -->
Type: grilling
Status: resolved
Assigned: claude
Blocked by: 03, 04

# Data Contract

## Question

What is the exact JSON format of `generated/skupper/model.json`? This is the interface between the extractor and the GT Lepiter views. Both sides must agree on it before either can be fully implemented.

Decide:

1. **Top-level structure**: Is the JSON a single object with entity-type keys (`{"intents": [...], "capabilities": [...], "resources": [...], ...}`)? Or a list of typed entities (`[{"type": "Intent", ...}, ...]`)? Or something else?

2. **Entity identity**: How is each entity uniquely identified within the file? A sequential integer id, a URI, a stable slug (e.g. `intent:make-service-available`)?

3. **Relationship representation**: Are relationships expressed as id references within entity objects (e.g. `{"id": "i1", "satisfiedBy": ["c1", "c2"]}`), or as a separate `relationships` section, or as a graph of edge objects?

4. **Provenance embedding**: Is provenance embedded within each entity object as a nested `provenance` key, or is it a parallel structure keyed by entity id?

5. **Platform variants**: How are the kube and non-kube ImplementationMechanism instances distinguished in the JSON?

6. **Ordering and stability**: What ordering guarantees does the extractor provide so that JSON diffs are readable and golden tests are stable? (e.g. entities sorted by id, relationships sorted by from+to)

7. **Schema validation**: Is the JSON validated against a generated JSON Schema (derived from the LinkML schema) as part of `just validate`? If yes, what tool generates the JSON Schema from LinkML?

The answer should include a concrete example JSON fragment representing the Connector/Listener traceability chain — enough to show the structure for each entity type and relationship type in the vertical slice.

## Answer

**All structural decisions settled by tickets 03 and 04. This ticket adds ordering, validation, and the concrete example.**

1. **Top-level structure**: Object with entity-type keys matching `SkupperModel`: `schema_version`, `intents`, `capabilities`, `resources`, `implementation_mechanisms`, `functions`, `configuration_entities`.

2. **Entity identity**: Stable slugs with type prefix — `intent:*`, `cap:*`, `resource:*`, `mech:*`, `func:*`, `config:*`.

3. **Relationship representation**: Forward ID references within entity objects — e.g. `"satisfied_by": ["cap:tcp-service-binding"]`, `"entry_point": "func:update-bridge-config-connector"`.

4. **Provenance embedding**: Nested `provenance` object within each entity. Required fields: `repository`, `file_path`, `extraction_method`. Optional: `git_commit`, `source_line`.

5. **Platform variants**: Two `ImplementationMechanism` objects — `mech:kube-bridge-config` (`platform: kubernetes`) and `mech:nonkube-bridge-config` (`platform: podman`).

6. **Ordering and stability**: Each entity array sorted by `id` alphabetically. JSON keys in definition order (Go `encoding/json` struct order).

7. **Schema validation**: Structural check only — `tools/validate-model.py` verifies JSON parses, all required top-level keys present, each entity has `id`/`name`, provenance has required fields and valid `extraction_method`. Run via `just validate`. No LinkML-derived JSON Schema for Phase 1.

**Concrete example**: `.scratch/skupper-okf-phase1/assets/gt-prototype/model-seed.json` — passes `just validate` and represents the full Connector/Listener traceability chain with all entity types and relationship types.

**New Justfile targets**: `just extract` (build + run extractor → `generated/skupper/model.json`) and `just validate` (structural check).
