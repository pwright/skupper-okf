<!-- wayfinder:prototype -->
Type: prototype
Status: resolved
Assigned: claude
Blocked by: 01

# GT Entry Point Prototype

## Question

What does the GT entry point look like in practice, and does it work? The spec needs to commit to a Lepiter page structure and a JSON load mechanism. This ticket produces a minimal working prototype — a Lepiter page that loads `generated/skupper/model.json` and displays a list of intents — to validate both the API surface and the user experience before the spec locks them down.

The prototype must:

1. Load a JSON file from a local path into a Smalltalk object graph (using whatever JSON library is confirmed by [GT API Surface in v1.1.723](01-gt-api-research.md))
2. Display a list of intent names from the loaded model
3. Be expressed as Smalltalk code in a Lepiter page (not a Tonel package)
4. Be evaluable via `bin/GlamorousToolkit-cli` or openable in the GT UI

Concretely answer:

- What is the correct Lepiter database path so GT can find the pages on startup or load?
- What is the Smalltalk snippet that opens an inspector on a loaded model object?
- What does the intent list look like in the GT inspector — which view class produces the most useful display?
- Does the prototype run without errors?

**Deliverable**: A Lepiter page file (`.lepiter` format or Smalltalk snippet file) in `.scratch/skupper-okf-phase1/assets/gt-prototype/` that can be loaded and evaluated. Link it from this ticket's answer. The spec will reference this prototype's approach as the GT skeleton.

## Answer

**Assets**: `.scratch/skupper-okf-phase1/assets/gt-prototype/`
- `model-seed.json` — minimal seed model (1 intent, 1 capability, 2 resources, 2 mechanisms)
- `load-intents.st` — CLI smoke test script
- `register-db.st` — one-time database registration script
- `skupper-okf.lepiter/lepiter.properties` — database metadata (schema 4.1)
- `skupper-okf.lepiter/e738i8a5the1immlk2wcoxigh.lepiter` — "Skupper OKF - Intent Inspector" page

**Lepiter database path**: Register once by running `register-db.st` via the CLI. This appends the absolute path to `{imageDirectory}/pharo-local/lepiter/logical-database.properties`. After GT restarts, the database appears in the green-dot database switcher. Path is machine-specific — each developer runs `register-db.st` once.

**Load snippet** (confirmed working in GT UI):
```smalltalk
| modelPath modelJson |
modelPath := FileLocator home / 'repos/sk/skupper-okf/generated/skupper/model.json'.
modelPath exists ifFalse: [
    modelPath := FileLocator home / 'repos/sk/skupper-okf/.scratch/skupper-okf-phase1/assets/gt-prototype/model-seed.json'].
modelJson := NeoJSONReader fromString: modelPath readStream contents.
modelJson
```
Evaluate with Ctrl+G in the Lepiter page. The last expression is the return value; GT opens the inspector automatically.

**Inspector view**: Plain `Dictionary` navigation is sufficient for Phase 1. GT's default inspector shows top-level keys; clicking `intents` drills into the array. No custom `<gtView>` methods or domain class needed. The intent/capability/mechanism chain is navigable via dictionary keys.

**Errors**: None. CLI smoke test clean; `pagesFromStore` loads 1 page; GT UI opens the page and evaluates the snippet without errors.

**Key gotchas learned**:
- Lepiter page files use `.lepiter` extension (not `.json`) in schema 4.1
- Filename = base-36 encoding of page UUID bytes in little-endian order
- `LeFilesystemMonitor` is absent — cannot create a `LeDatabase` programmatically headlessly; use `LeLocalStore` directly for `pagesFromStore`
- `addRegisteredDirectory:` + `save` on `LeLogicalDatabaseProperties defaultForGlamorousToolkit` correctly registers the database; GT must be restarted to pick it up
