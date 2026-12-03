<!-- wayfinder:grilling -->
Type: grilling
Status: resolved
Assigned: claude

# Extractor Architecture

## Question

What is the Go extractor's internal structure, and what does it extract from each of the five target packages? The spec needs a concrete architecture — package layout, extraction strategy per target, and how the two platform paths are represented in the output — so that a future agent session can implement it without re-making structural decisions.

Decide:

1. **Module structure**: What Go packages does `tools/skupper-extractor/` contain? (e.g. `main`, `extract`, `model`, `output`?) What are their responsibilities?

2. **go/packages invocation**: What `packages.Load` mode flags are needed? (`NeedTypes`, `NeedSyntax`, `NeedTypesInfo`, `NeedDeps`…) What patterns are passed to load exactly the five target packages: `pkg/apis/skupper/v2alpha1`, `internal/site`, `internal/qdr`, `internal/kube/site`, `internal/nonkube/common`?

3. **Per-package extraction strategy**:
   - `pkg/apis/skupper/v2alpha1`: extract struct types (Connector, Listener, their Spec/Status) and their fields
   - `internal/site`: extract `Bindings` struct and the `UpdateBridgeConfigForConnector/Listener` functions; identify what calls what
   - `internal/qdr`: extract `TcpEndpoint`, `BridgeConfig`, `RouterConfig` struct definitions
   - `internal/kube/site`: extract `Site.CheckConnector` and `Site.CheckListener` as ImplementationMechanism instances
   - `internal/nonkube/common`: extract `createRouterConfig` as the non-kube ImplementationMechanism

4. **Platform variant representation**: The kube and non-kube paths share `Bindings` but differ at application. How does the extractor represent this in the output — a `platform` field on the mechanism entity, two separate mechanism entities with a shared `Bindings` reference, or something else?

5. **Call graph depth**: Does the extractor trace the full call chain from CheckConnector → UpdateBridgeConfigForConnector → AddTcpConnector, or does it stop at the first level and rely on explicit curation to link functions? What is the extraction depth limit?

6. **Build tags**: The Skupper source uses build tags (e.g. `integration` for some tests). Does the extractor need to pass build tag flags to `packages.Load`, or is the five-package scope small enough to avoid the issue?

The answer should be expressed as a concrete directory tree for `tools/skupper-extractor/` and pseudocode or Go interface signatures for the key extraction functions.

## Answer

**Directory tree:**
```
tools/skupper-extractor/
  go.mod            # module skupper-extractor; requires golang.org/x/tools only
  main.go           # CLI flags (--source, --out, --commit), orchestration, JSON write
  model/
    model.go        # Go structs matching the analysis-layer LinkML schema
  extract/
    apis.go         # pkg/apis/skupper/v2alpha1 → []Resource
    site.go         # internal/site → []Resource (Bindings), []Function
    qdr.go          # internal/qdr → []Resource, []ConfigurationEntity
    kube.go         # internal/kube/site → []ImplementationMechanism, []Function
    nonkube.go      # internal/nonkube/common → []ImplementationMechanism, []Function
```

**go/packages invocation** (in `main.go`):
```go
cfg := &packages.Config{
    Dir:  sourceDir, // from --source flag; Skupper source at /home/.../repos/sk/skupper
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
No `NeedDeps` — call graph tracing not needed. No replace directive in go.mod.

**Extraction signatures** (`extract/*.go`):
```go
func ExtractAPIs(pkg *packages.Package, commit string) []model.Resource
// Finds by name: Connector, ConnectorSpec, Listener, ListenerSpec
// Returns Resource{Kind:"crd"} for each

func ExtractSite(pkg *packages.Package, commit string) ([]model.Resource, []model.Function)
// Resource: Bindings{Kind:"struct"}
// Functions: UpdateBridgeConfigForConnector, UpdateBridgeConfigForListener

func ExtractQDR(pkg *packages.Package, commit string) ([]model.ConfigurationEntity, []model.Resource)
// ConfigurationEntity: TcpEndpoint, BridgeConfig
// Resource: RouterConfig{Kind:"struct"}

func ExtractKube(pkg *packages.Package, commit string) ([]model.ImplementationMechanism, []model.Function)
// Functions: (*Site).CheckConnector (line 1083), (*Site).CheckListener (line 1173)
// Returns ImplementationMechanism{Platform:"kubernetes", EntryPoint:"func:check-connector"}

func ExtractNonKube(pkg *packages.Package, commit string) ([]model.ImplementationMechanism, []model.Function)
// Function: (*FileSystemConfigurationRenderer).Render (exported; createRouterConfig is private impl detail)
// Returns ImplementationMechanism{Platform:"podman", EntryPoint:"func:fs-render"}
```

**Per-package strategy:** Name-matching only — hardcoded target names, no full traversal. Each `Extract*` function walks the package's `TypesInfo.Defs` and `Syntax` to find declarations by identifier name.

**Platform variant:** Two `ImplementationMechanism` instances in output, tagged `platform: kubernetes` and `platform: podman`. `produces_config` links (mechanism → ConfigurationEntity) are set by curation in `model-seed.json`, not by the extractor.

**Call graph depth:** Stop at entry point. No automatic call chain tracing. The extractor records that `CheckConnector` exists; the curation layer records that it eventually produces a `TcpEndpoint`.

**Build tags:** None needed. Only `zz_generated.deepcopy.go` has a tag (`!ignore_autogenerated`) and loads normally since `ignore_autogenerated` is never set.

**Source path correction:** Skupper source is at `/home/paulwright/repos/sk/skupper/` — relative to `tools/skupper-extractor/` that is `../../../skupper` (not `../human/skupper/` as the map originally stated). The `--source` flag takes an absolute path at runtime.
