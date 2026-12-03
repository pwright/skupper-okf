# GT — Glamorous Toolkit Integration Guide

The GT integration gives you a navigable inspector over the Skupper analysis model: click from a user intent down to the Go functions and config structs that implement it.

## Setup (once per developer)

```bash
just register-gt   # registers the .lepiter database; restart GT after
just open-gt       # opens the GT UI
```

Navigate to the **Skupper OKF** database in the green-dot database switcher. Open the **"Skupper OKF - Intent Inspector"** page, place the cursor at the bottom of the code snippet, and press **Ctrl+G** to evaluate. GT opens an inspector on `model.json`.

## Current coverage

**4 intents**, each navigable to implementation:

| Intent | Key resources | Kube mechanism | Nonkube mechanism |
|---|---|---|---|
| Connect workload to remote service | Connector, Listener | CheckConnector, CheckListener | Render |
| Deploy and initialize a Skupper site | Site, SiteSpec | Reconcile | Render |
| Link two Skupper sites | Link, AccessGrant, AccessToken | CheckLink | Render |
| Control how the router accepts connections | RouterAccess | CheckRouterAccess | Render |

**15 resources** extracted from `pkg/apis/skupper/v2alpha1/types.go` — all major CRD and spec types.

**6 implementation mechanisms** — one kube reconciliation entry point per resource type, plus the shared nonkube `FileSystemConfigurationRenderer.Render`.

**7 functions** extracted from `internal/site`, `internal/kube/site`, `internal/nonkube/common`.

**2 configuration entities** — `TcpEndpoint`, `BridgeConfig` from `internal/qdr`.

## Refreshing the model

```bash
just extract    # runs the Go extractor → generated/skupper/model.json
just validate   # structural check on model.json
```

Then re-evaluate the snippet in GT (Ctrl+G). GT reads the file on demand — it does not auto-refresh.

---

## Extending coverage

### Add a new intent (no code changes needed)

If the resources and mechanisms you need are already extracted, you only need to edit `model-seed.json`:

**File**: `.scratch/skupper-okf-phase1/assets/gt-prototype/model-seed.json`

Add an intent entry and a capability entry. Use IDs from the extracted `generated/skupper/model.json` for `realized_by` and `implemented_by`.

```json
{
  "id": "intent:your-new-intent",
  "name": "Human-readable name",
  "description": "What the operator is trying to achieve.",
  "satisfied_by": ["cap:your-capability"]
},
```

```json
{
  "id": "cap:your-capability",
  "name": "Capability name",
  "description": "What the system does technically.",
  "realized_by": ["resource:some-crd"],
  "implemented_by": ["mech:some-mechanism", "mech:fs-config-render"]
}
```

Run `just extract && just validate`, then re-evaluate in GT.

### Extract more resource types from v2alpha1

**File**: `tools/skupper-extractor/extract/apis.go`

Add names to the `targets` map:

```go
targets := map[string]bool{
    // existing...
    "Certificate":     true,
    "CertificateSpec": true,
    // etc.
}
```

The extractor name-matches these in `pkg/apis/skupper/v2alpha1/types.go`. All types in that file are available. After adding them, run `just extract` — the new `resource:*` IDs appear in `model.json` and can be referenced in `model-seed.json`.

### Extract from a new package

**File**: `tools/skupper-extractor/main.go`

Add the package import path to the `patterns` slice, then write a new extractor in `tools/skupper-extractor/extract/`:

```go
// In main.go patterns:
"github.com/skupperproject/skupper/internal/your/package",
```

```go
// New file: extract/yourpkg.go
func ExtractYourPkg(pkg *packages.Package, fset *token.FileSet, commit, sourceDir string) ([]model.Resource, []model.Function) {
    typeDecls := findTypeDecls(fset, pkg.Syntax, map[string]bool{"YourType": true})
    // ... build and return model entities
}
```

Wire it in `main.go` alongside the other `Extract*` calls.

### Add a new kube entry point

**File**: `tools/skupper-extractor/extract/kube.go`

Add a row to `kubeTargets`, `kubeMechID`, and `kubeMechName`:

```go
{name: "CheckCertificate", receiver: "Site", id: "func:check-certificate"},
```

```go
"func:check-certificate": "mech:check-certificate",
```

```go
"mech:check-certificate": "Site.CheckCertificate (kube)",
```

---

## Making the model more readable

### Yes, edit model-seed.json

`model-seed.json` is the curation layer. It's the right place to:
- **Add descriptions** to intents and capabilities — they appear in the GT inspector when you click an entity
- **Fix names** — if an auto-generated name like "intent:deploy-site" reads better as "Deploy Skupper on Kubernetes", change it in the seed
- **Add or reorganise intents** — split, merge, or rename without touching any code

The seed's `intents` and `capabilities` arrays are merged verbatim into `model.json` on every `just extract` run. The resources, mechanisms, functions, and config entities in the seed are ignored (the extractor owns those).

### What you cannot fix in model-seed.json

- **Resource names and IDs** — derived from Go type names by the extractor; rename the Go types to rename the entities (not practical)
- **Missing provenance** — the extractor sets file paths and line numbers from the source; you can't override them in the seed
- **Mechanism names** — set in `kube.go` / `nonkube.go`; edit those files to change how mechanisms are labelled

### Add custom GT views (future)

Right now the inspector shows plain dictionaries. To get richer views:
1. Create a Smalltalk domain class in a Lepiter snippet (or a Tonel package)
2. Add `<gtView>` methods that render intents, capabilities, and the traceability chain as columned lists or Mondrian graphs
3. The GT API surface validated in Phase 1 supports: `GtPhlowListView`, `GtPhlowColumnedListView`, `GtMondrian` (graph), `GtPhlowTextView`

This is a Phase 2 decision — the data model is stable enough to build views on now.
