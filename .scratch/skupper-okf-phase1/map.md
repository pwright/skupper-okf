<!-- wayfinder:map -->

## Destination

A clear, agent-executable spec for Phase 1 (vertical slice): extended LinkML schema draft, Go extractor interface definition, GT Lepiter skeleton, data contract, and a narrative `spec.md` — all in `.scratch/skupper-okf-phase1/`. Enough that a fresh agent session can build Phase 1 without re-making any of the decisions this map resolves.

## Notes

Domain: software comprehension tooling for Skupper V2. See `CONTEXT.md` for vocabulary and `docs/adr/` for architectural decisions.

Skills: consult `grilling` + `domain-modeling` for grilling tickets; `prototype` for prototype tickets; `research` for research tickets.

**GT**: installed at `~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/`. Use `bin/GlamorousToolkit-cli` for headless evaluation. Source is baked into the image (no `.st` files). API surface must be validated via CLI before the spec commits to any GT API names.

**Extractor**: `golang.org/x/tools v0.43.0` is already in Skupper's `go.mod`. Extractor goes in `tools/skupper-extractor/` with its own `go.mod`. It uses `go/packages` to load Skupper source from `../human/skupper/` by local path. CLI: `skupper-extract --source /path/to/skupper --out model.json`. Output: `generated/skupper/model.json`.

**Traceability chain (Connector/Listener path)**:
- Resources: `pkg/apis/skupper/v2alpha1/types.go` — `Connector`, `Listener`, their Spec and Status types
- Shared mechanism: `internal/site/bindings.go` — `Bindings` struct; `internal/site/connector.go:UpdateBridgeConfigForConnector`, `internal/site/listener.go:UpdateBridgeConfigForListener`
- Config entities: `internal/qdr/qdr.go` — `TcpEndpoint`, `BridgeConfig`, `RouterConfig`
- Kube application: `internal/kube/site/site.go` — AMQP management diff
- Non-kube application: `internal/nonkube/common/fs_config_renderer.go` — writes `skrouterd.json`
- Tests: `internal/site/connector_test.go`, `internal/site/listener_test.go`, `internal/kube/site/bindings_test.go`

**Schema**: extend `sources/linkml/skupper-user-config.yaml` (prefix `skupper:`). Minimum entity types for the vertical slice: Intent, Capability, Resource, ResourceProperty, ImplementationMechanism, Function, ConfigurationEntity, Evidence. See `docs/adr/0001-unified-linkml-schema.md`.

## Decisions so far

- [GT API Surface in v1.1.723](issues/01-gt-api-research.md): GtMondrian, GtPhlowListView, GtPhlowColumnedListView, LeDatabase, LeLocalStore, NeoJSONReader all present; `GtPhlowDeclarativeView` absent; CLI works via script files with `Smalltalk snapshot: false andQuit: true`; `Transcript nl` does not work headlessly — use `String lf`.
- [GT Entry Point Prototype](issues/02-gt-entry-prototype.md): Register `.lepiter` database via `register-db.st` once (absolute path in `logical-database.properties`); load model with `NeoJSONReader`; plain Dictionary inspector is sufficient for Phase 1 — no domain class or custom `<gtView>` needed; prototype runs without errors in both CLI and GT UI.
- [Schema Entity and Relationship Design](issues/03-schema-design.md): Forward-only references; nested `Provenance` sub-object; `platform` slot on `ImplementationMechanism`; `ExtractionMethod` enum (extracted/inferred/curated); `ResourceProperty` and `Evidence` skipped; full fragment in `.scratch/skupper-okf-phase1/assets/schema-fragment.yaml`.
- [Extractor Architecture](issues/04-extractor-architecture.md): Layered structure (`main`, `model/`, `extract/`); `--source` flag + `packages.Config{Dir}`, no replace directive; name-matching strategy per package; `CheckConnector`/`CheckListener` as kube entry points, `Render` as nonkube; call graph depth = entry point only (curation for config entity links); no build tags needed; source path is `../../../skupper` not `../human/skupper/`.
- [Data Contract](issues/05-data-contract.md): `SkupperModel` JSON with 7 top-level keys; stable slug IDs (`intent:*`, `cap:*`, etc.); forward ID references for relationships; nested provenance; sorted by `id`; structural validation via `tools/validate-model.py` (`just validate`); seed model in `assets/gt-prototype/model-seed.json` passes validation.
- [open-gt Justfile Target](issues/06-open-gt-target.md): `just open-gt` launches `$gt_dir/bin/GlamorousToolkit`; `just register-gt` runs `register-db.st` via CLI as a one-time setup; `gt_dir` is a justfile variable defaulting to `~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723`; no registration dependency on `open-gt`.

## Not yet specified

<!-- nothing: all specifiable questions are now ticketed -->

## Out of scope

- Phases 2–5: additional intents, multiple platforms, constraint modelling, executable documentation
- CodeCharta integration (`skupper.cc.json.gz` is a separate tool, not the extraction output)
- Python script pipeline changes (Quartz/static site, CRD extraction)
- Generic code metrics, quality dashboards, or decorative visualisations
- Skupper V1 behaviour or historical architectural evolution
