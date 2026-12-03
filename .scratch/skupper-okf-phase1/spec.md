# Phase 1 Spec: Skupper OKF Vertical Slice

**What this is**: An agent-executable specification for Phase 1 of the Skupper Intent-to-Implementation Explorer. A fresh agent session should be able to implement everything here without making any structural decisions — those are settled. Where a decision was made, the rationale is in the corresponding issue file in `issues/`.

**Scope**: One traceability chain end-to-end — the Connector/Listener intent through to router configuration entities. Five deliverables: schema extension, Go extractor, data contract (the JSON model), GT Lepiter skeleton, and Justfile targets.

**What already exists** in this directory:
- `assets/schema-fragment.yaml` — the complete LinkML fragment, ready to merge
- `assets/gt-prototype/model-seed.json` — seed model that passes validation
- `assets/gt-prototype/load-intents.st` — CLI smoke test
- `assets/gt-prototype/register-db.st` — one-time GT database registration
- `assets/gt-prototype/skupper-okf.lepiter/` — Lepiter database with one working page

---

## Environment

| Item | Value |
|---|---|
| Skupper source | `/home/paulwright/repos/sk/skupper/` |
| GT install | `~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/` |
| GT CLI binary | `bin/GlamorousToolkit-cli` |
| GT UI binary | `bin/GlamorousToolkit` |
| Extractor location | `tools/skupper-extractor/` (new module, relative to repo root) |
| Extractor output | `generated/skupper/model.json` |
| Lepiter database | `.scratch/skupper-okf-phase1/assets/gt-prototype/skupper-okf.lepiter/` |
| Extractor Go deps | `golang.org/x/tools v0.43.0` (already in Skupper's `go.mod`; extractor has its own `go.mod`) |

---

## Part 1: LinkML Schema Extension

**File to modify**: `sources/linkml/skupper-user-config.yaml`

Merge the contents of `assets/schema-fragment.yaml` into it. The fragment adds:

- **Enum `ExtractionMethod`**: three values — `extracted`, `inferred`, `curated`
- **Class `Provenance`**: source-location metadata attached to extracted entities
- **Class `SkupperModel`**: root container (seven top-level array slots)
- **Classes `Intent`, `Capability`, `Resource`, `ImplementationMechanism`, `Function`, `ConfigurationEntity`**: the analysis-layer entity types

**Dependency**: The fragment references the existing `Platform` enum already in `skupper-user-config.yaml` (`platform` slot on `ImplementationMechanism`). Do not redefine it.

**What is not in Phase 1**:
- `ResourceProperty` — skipped; resources are captured at type level, not field level
- `Evidence` — skipped; provenance on each entity serves the same purpose
- Inverse/backward relationship slots — deferred to a later phase

---

## Part 2: Go Extractor (`tools/skupper-extractor/`)

### Module layout

```
tools/skupper-extractor/
  go.mod            # module skupper-extractor; requires golang.org/x/tools only
  main.go           # CLI flags, orchestration, JSON write
  model/
    model.go        # Go structs matching the analysis-layer schema
  extract/
    apis.go         # pkg/apis/skupper/v2alpha1 → []Resource
    site.go         # internal/site → []Resource, []Function
    qdr.go          # internal/qdr → []ConfigurationEntity, []Resource
    kube.go         # internal/kube/site → []ImplementationMechanism, []Function
    nonkube.go      # internal/nonkube/common → []ImplementationMechanism, []Function
```

### CLI interface

```
skupper-extract --source /path/to/skupper --out /path/to/model.json [--commit <sha>]
```

The `--source` flag is an absolute path to the Skupper source tree. At runtime it is `/home/paulwright/repos/sk/skupper/`. The `--commit` flag is optional; when omitted, provenance records `git_commit: ""`.

### `model/model.go` — Go structs

```go
package model

type SkupperModel struct {
    SchemaVersion           string                   `json:"schema_version"`
    Intents                 []Intent                 `json:"intents"`
    Capabilities            []Capability             `json:"capabilities"`
    Resources               []Resource               `json:"resources"`
    ImplementationMechanisms []ImplementationMechanism `json:"implementation_mechanisms"`
    Functions               []Function               `json:"functions"`
    ConfigurationEntities   []ConfigurationEntity    `json:"configuration_entities"`
}

type Provenance struct {
    Repository      string `json:"repository"`
    GitCommit       string `json:"git_commit,omitempty"`
    FilePath        string `json:"file_path"`
    SourceLine      int    `json:"source_line,omitempty"`
    ExtractionMethod string `json:"extraction_method"`
}

type Intent struct {
    ID          string     `json:"id"`
    Name        string     `json:"name"`
    Description string     `json:"description,omitempty"`
    SatisfiedBy []string   `json:"satisfied_by"`
    Provenance  *Provenance `json:"provenance,omitempty"`
}

type Capability struct {
    ID           string     `json:"id"`
    Name         string     `json:"name"`
    Description  string     `json:"description,omitempty"`
    RealizedBy   []string   `json:"realized_by"`
    ImplementedBy []string  `json:"implemented_by"`
    Provenance   *Provenance `json:"provenance,omitempty"`
}

type Resource struct {
    ID          string     `json:"id"`
    Name        string     `json:"name"`
    Kind        string     `json:"kind"`
    Description string     `json:"description,omitempty"`
    Provenance  Provenance `json:"provenance"`
}

type ImplementationMechanism struct {
    ID            string     `json:"id"`
    Name          string     `json:"name"`
    Platform      string     `json:"platform"`
    EntryPoint    string     `json:"entry_point"`
    ProducesConfig []string  `json:"produces_config"`
    Provenance    Provenance `json:"provenance"`
}

type Function struct {
    ID         string     `json:"id"`
    Name       string     `json:"name"`
    Package    string     `json:"package"`
    Signature  string     `json:"signature,omitempty"`
    Provenance Provenance `json:"provenance"`
}

type ConfigurationEntity struct {
    ID          string     `json:"id"`
    Name        string     `json:"name"`
    Description string     `json:"description,omitempty"`
    Provenance  Provenance `json:"provenance"`
}
```

### `main.go` — packages.Load invocation

```go
cfg := &packages.Config{
    Dir:  sourceDir, // value of --source flag
    Mode: packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
}
pkgs, err := packages.Load(cfg,
    "github.com/skupperproject/skupper/pkg/apis/skupper/v2alpha1",
    "github.com/skupperproject/skupper/internal/site",
    "github.com/skupperproject/skupper/internal/qdr",
    "github.com/skupperproject/skupper/internal/kube/site",
    "github.com/skupperproject/skupper/internal/nonkube/common",
)
```

No `NeedDeps` — full call-graph tracing is not needed. No replace directive in `go.mod`.

**Build tags**: None needed. The only tagged file (`zz_generated.deepcopy.go`, tag `!ignore_autogenerated`) loads normally because the `ignore_autogenerated` tag is never set.

### `extract/*.go` — extraction function signatures

Each function receives the loaded `*packages.Package` for its target package and the commit SHA (may be empty string).

```go
// apis.go
func ExtractAPIs(pkg *packages.Package, commit string) []model.Resource
// Name-matches: Connector, ConnectorSpec, Listener, ListenerSpec
// Returns Resource{Kind: "crd"} for each
// Source: pkg/apis/skupper/v2alpha1/types.go

// site.go
func ExtractSite(pkg *packages.Package, commit string) ([]model.Resource, []model.Function)
// Resource: Bindings{Kind: "struct"} from internal/site/bindings.go:74
// Functions: UpdateBridgeConfigForConnector, UpdateBridgeConfigForListener

// qdr.go
func ExtractQDR(pkg *packages.Package, commit string) ([]model.ConfigurationEntity, []model.Resource)
// ConfigurationEntity: TcpEndpoint, BridgeConfig from internal/qdr/qdr.go
// Resource: RouterConfig{Kind: "struct"}

// kube.go
func ExtractKube(pkg *packages.Package, commit string) ([]model.ImplementationMechanism, []model.Function)
// Entry points (name-matched): (*Site).CheckConnector (line 1083), (*Site).CheckListener (line 1173)
// Returns ImplementationMechanism{Platform: "kubernetes", EntryPoint: "func:check-connector"}
// Source: internal/kube/site/site.go

// nonkube.go
func ExtractNonKube(pkg *packages.Package, commit string) ([]model.ImplementationMechanism, []model.Function)
// Entry point: (*FileSystemConfigurationRenderer).Render (line 72, exported)
// createRouterConfig is private impl detail — not extracted
// Returns ImplementationMechanism{Platform: "podman", EntryPoint: "func:fs-config-render"}
// Source: internal/nonkube/common/fs_config_renderer.go
```

**Extraction strategy**: Name-matching only. Each `Extract*` function walks `TypesInfo.Defs` and `Syntax` to find declarations by hardcoded identifier names. No full package traversal, no automatic call-chain tracing.

**Call graph depth**: Stop at entry point. The extractor records that `CheckConnector` exists; the curation layer (in `model-seed.json`) records that it eventually produces a `TcpEndpoint`. This depth boundary is intentional.

**Platform representation**: Two `ImplementationMechanism` instances in output — one tagged `platform: kubernetes`, one tagged `platform: podman`. The `produces_config` links (mechanism → ConfigurationEntity) are set by curation in `model-seed.json`, not by the extractor.

### JSON output ordering

Sort each entity array by `id` alphabetically before writing. JSON keys follow struct definition order (Go `encoding/json`). This keeps diffs readable and golden tests stable.

---

## Part 3: Data Contract (`generated/skupper/model.json`)

The file is the interface between the extractor and the GT Lepiter views. Both sides must agree on this structure.

### Top-level shape

```json
{
  "schema_version": "0.1.0",
  "intents": [...],
  "capabilities": [...],
  "resources": [...],
  "implementation_mechanisms": [...],
  "functions": [...],
  "configuration_entities": [...]
}
```

### Identity scheme

Stable slugs with type prefix:

| Type | Prefix | Example |
|---|---|---|
| Intent | `intent:` | `intent:connector-to-listener` |
| Capability | `cap:` | `cap:tcp-service-binding` |
| Resource | `resource:` | `resource:connector` |
| ImplementationMechanism | `mech:` | `mech:kube-bridge-config` |
| Function | `func:` | `func:update-bridge-config-connector` |
| ConfigurationEntity | `config:` | `config:tcp-endpoint` |

### Relationship representation

Forward ID references within entity objects. Example:

```json
{
  "id": "cap:tcp-service-binding",
  "realized_by": ["resource:connector", "resource:listener"],
  "implemented_by": ["mech:kube-bridge-config", "mech:nonkube-bridge-config"]
}
```

No separate `relationships` section. No graph-of-edges encoding.

### Provenance embedding

Nested `provenance` object within each entity. Required fields: `repository`, `file_path`, `extraction_method`. Optional: `git_commit`, `source_line`.

```json
"provenance": {
  "repository": "skupper",
  "file_path": "internal/site/bindings.go",
  "source_line": 74,
  "extraction_method": "extracted"
}
```

`extraction_method` is one of: `extracted`, `inferred`, `curated`.

### Concrete example

`assets/gt-prototype/model-seed.json` is the canonical example. It represents the full Connector/Listener traceability chain with all entity types and passes `just validate`. Use it as the reference when implementing.

**Entities in the vertical slice**:

| ID | Type | Notes |
|---|---|---|
| `intent:connector-to-listener` | Intent | Curated |
| `cap:tcp-service-binding` | Capability | Curated |
| `resource:connector` | Resource | Extracted from `pkg/apis/skupper/v2alpha1/types.go` |
| `resource:listener` | Resource | Extracted from `pkg/apis/skupper/v2alpha1/types.go` |
| `resource:bindings` | Resource | Extracted from `internal/site/bindings.go:74` |
| `mech:kube-bridge-config` | ImplementationMechanism | `platform: kubernetes` |
| `mech:nonkube-bridge-config` | ImplementationMechanism | `platform: podman` |
| `func:update-bridge-config-connector` | Function | `internal/site/connector.go` |
| `func:update-bridge-config-listener` | Function | `internal/site/listener.go` |
| `func:fs-config-render` | Function | `internal/nonkube/common/fs_config_renderer.go:72` |
| `config:tcp-endpoint` | ConfigurationEntity | `internal/qdr/qdr.go` |
| `config:router-config` | ConfigurationEntity | `internal/qdr/qdr.go` |

### Validation

`tools/validate-model.py` performs structural validation only. It checks:
- JSON parses
- All seven top-level keys present
- Each entity has `id` and `name`
- Provenance has required fields (`repository`, `file_path`, `extraction_method`)
- `extraction_method` is one of the three allowed values

No LinkML-derived JSON Schema for Phase 1. Run via `just validate`.

---

## Part 4: GT Lepiter Skeleton

### Setup (one-time per developer)

```bash
just register-gt   # registers the .lepiter database with GT
# then restart GT
just open-gt       # opens GT UI
```

The registration step writes the absolute path of `assets/gt-prototype/skupper-okf.lepiter/` into GT's `logical-database.properties`. After GT restarts, the database appears in the green-dot database switcher.

### Database

Location: `.scratch/skupper-okf-phase1/assets/gt-prototype/skupper-okf.lepiter/`

Schema: Lepiter 4.1 (file extension `.lepiter`, not `.json`). Page filenames are base-36 encodings of UUID bytes in little-endian order.

The database contains one working page: **"Skupper OKF - Intent Inspector"**.

### Load snippet (confirmed working in GT UI and CLI)

```smalltalk
| modelPath modelJson |
modelPath := FileLocator home / 'repos/sk/skupper-okf/generated/skupper/model.json'.
modelPath exists ifFalse: [
    modelPath := FileLocator home / 'repos/sk/skupper-okf/.scratch/skupper-okf-phase1/assets/gt-prototype/model-seed.json'].
modelJson := NeoJSONReader fromString: modelPath readStream contents.
modelJson
```

Evaluate with **Ctrl+G** in the Lepiter page. The last expression is the inspector target; GT opens the default inspector automatically.

**Inspector approach**: Plain `Dictionary` navigation — no custom `<gtView>` methods, no domain class. GT's default inspector shows top-level keys; clicking `intents` drills into the array. This is sufficient for Phase 1.

### GT API gotchas (validated against v1.1.723)

| Issue | Correct form |
|---|---|
| `Transcript nl` does not work headlessly | Use `String lf` for all newlines |
| `Smalltalk exit: 0` returns code 1 | Use `Smalltalk snapshot: false andQuit: true` |
| `GtPhlowDeclarativeView` is absent | Do not reference it |
| CLI `eval` subcommand does not exist | Only script file arguments work |
| Image startup takes 15–20 s | Use `timeout 90` to prevent hangs |
| `LeFilesystemMonitor` is absent | Cannot create `LeDatabase` programmatically headlessly; use `LeLocalStore` directly |

### CLI invocation pattern

```bash
~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/bin/GlamorousToolkit-cli \
  ~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/GlamorousToolkit.image \
  /path/to/script.st
```

Suppress deprecation noise from image startup: append `2>/dev/null` or `2>&1 | grep -v DeprecationPerformedNotification`.

---

## Part 5: Justfile Targets

Add to `justfile` (the `gt_dir` variable goes near the top; the two targets go with other tool targets):

```just
gt_dir := env_var_or_default("GT_DIR", env_var("HOME") + "/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723")

# Register the Skupper OKF Lepiter database with GT (one-time setup per developer; restart GT after)
register-gt:
    {{gt_dir}}/bin/GlamorousToolkit-cli -- .scratch/skupper-okf-phase1/assets/gt-prototype/register-db.st

# Open Glamorous Toolkit UI (run `just register-gt` once first)
open-gt:
    {{gt_dir}}/bin/GlamorousToolkit
```

The existing `extract` and `validate` targets are already in `justfile` (lines 165–171). Verify that the `extract` target's `--source` path resolves correctly to the Skupper source tree at `/home/paulwright/repos/sk/skupper/`. The current path `../../human/skupper` resolves to `human/skupper/` relative to the repo root; update if the actual source is at `../../../skupper` relative to `tools/skupper-extractor/`.

---

## Verification Checklist

A complete Phase 1 implementation passes all of these:

- [ ] `just validate` passes against `generated/skupper/model.json`
- [ ] `just extract` builds without errors and produces `generated/skupper/model.json`
- [ ] `just validate` passes against the extracted model
- [ ] `load-intents.st` runs via GT CLI and prints intent/capability names to stderr without errors
- [ ] `just register-gt` completes without errors (first run)
- [ ] `just open-gt` launches the GT UI
- [ ] The "Skupper OKF - Intent Inspector" page appears in the green-dot database switcher
- [ ] Evaluating the load snippet in the page opens a Dictionary inspector on the model
- [ ] Navigating `intents` → first item shows `id` and `name` fields
- [ ] `sources/linkml/skupper-user-config.yaml` contains all classes from `assets/schema-fragment.yaml`
