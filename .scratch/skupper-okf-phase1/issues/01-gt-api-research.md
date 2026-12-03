<!-- wayfinder:research -->
Type: research
Status: resolved

# GT API Surface in v1.1.723

## Question

What GT APIs are available in the installed Glamorous Toolkit v1.1.723 image for building custom inspectors, Phlow views, Mondrian graph visualisations, and Lepiter notebooks? The spec must commit to specific class and method names; this ticket produces the authoritative list so the spec does not reference APIs that do not exist.

Specifically determine:

1. **Phlow views**: What is the protocol for defining a custom `gtView` method? What view classes exist (list view, column view, text view, explicit view)? How is a view registered on an object?

2. **Mondrian**: Is `GtMondrian` available? What is the API for creating nodes and edges? What layout classes exist?

3. **Inspector**: How does `GtInspector` open on an object? Is there a programmatic API or is it always interactive?

4. **Lepiter**: Is `LeDatabase` available? How does one load a Lepiter database from a local directory path? How does one create and add pages programmatically?

5. **JSON loading**: Is `NeoJSON` or similar available for reading a JSON file into a Smalltalk dictionary/object graph? What is the API?

6. **Headless evaluation**: Confirm that `bin/GlamorousToolkit-cli` can evaluate a Smalltalk expression and print its result to stdout without a display.

**Method**: Run small Smalltalk snippets through `~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/bin/GlamorousToolkit-cli` using the `eval` or `st` subcommand (determine the correct invocation first). Use `Smalltalk at: #GtMondrian ifAbsent: [nil]` style introspection to check class existence. Use `GtMondrian superclass name` etc. to discover the API surface.

**Output**: A structured summary of confirmed APIs with exact class and method names, and a list of anything that was absent or behaved differently than expected.

## Answer

### Working CLI invocation

```bash
~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/bin/GlamorousToolkit-cli \
  ~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/GlamorousToolkit.image \
  /path/to/script.st
```

- Stderr carries heavy `DeprecationPerformedNotification` noise from image startup; suppress with `2>/dev/null`.
- Transcript output goes to **stderr** (not stdout). To separate script output from deprecation noise, grep for a known prefix or use `2>&1 | grep -v "DeprecationPerformedNotification"`.
- Exit the image with `Smalltalk snapshot: false andQuit: true` (not `Smalltalk exit:` — that returns code 1 in this image).
- **Critical gotcha**: `Transcript nl` does NOT work. `NonInteractiveTranscript` does not understand `#nl`. Use `String lf` for newlines: `Transcript show: 'line1' , String lf`.
- Image startup takes ~15–20 seconds. Use `timeout 90` to prevent hangs.
- The `eval` argument to the CLI (e.g. `cli image eval "..."`) is NOT a supported subcommand. Only script files work.

### Classes confirmed present

| Class | Present | Notes |
|---|---|---|
| `GtMondrian` | ✓ | Full graph visualization |
| `GtInspector` | ✓ | Inspector (UI only, not useful headless) |
| `GtPhlowView` | ✓ | Base view class |
| `GtPhlowListView` | ✓ | List view |
| `GtPhlowColumnedListView` | ✓ | Columned list view |
| `GtPhlowTextView` | ✓ | Text view |
| `GtPhlowExplicitView` | ✓ | Explicit element view |
| `GtPhlowProtoView` | ✓ | Prototype view |
| `GtPhlowViewsCollector` | ✓ | View discovery via pragmas |
| `LeDatabase` | ✓ | Lepiter database |
| `LePage` | ✓ | Lepiter page |
| `LeLocalStore` | ✓ | Local filesystem Lepiter store |
| `NeoJSONReader` | ✓ | JSON parsing |
| `STONJSON` | ✓ | STON/JSON (alternative) |
| `GtPhlowDeclarativeView` | **ABSENT** | Do not reference in spec |

### Phlow view protocol

Views are discovered via the `#gtView` pragma. `GtPhlowViewsCollector defaultPragmaNames` returns `#(#gtView)`.

Pattern for defining a custom view on a domain object:

```smalltalk
MyDomainObject >> gtIntentsFor: aView
    <gtView>
    ^ aView list
        title: 'Intents';
        items: [self intents];
        itemText: [:each | each name]
```

The method must:
1. Be annotated with `<gtView>`
2. Accept a single argument (the view builder, conventionally named `aView`)
3. Return a configured view object (e.g. `aView list`, `aView columnedList`, `aView text`, `aView explicit`)

### GtMondrian API (confirmed instance methods)

```
asElement         asPannableElement    asScalableElement
nodes             edges                layout
with:do:          nodeAt:ifAbsent:     nodeAt:put:
nodeElements      edgeElements         positions
root              topStep
```

Usage pattern:
```smalltalk
| mondrian |
mondrian := GtMondrian new.
mondrian nodes with: myCollection do: [:each | mondrian node].
mondrian edges connect: myEdges from: [:e | e from] to: [:e | e to].
mondrian layout force.
^ mondrian asElement
```

### GtPhlowListView key methods

```
items:            itemText:            itemElement:
itemFormat:       itemId:              send:
display:          transformation:      format:
```

### GtPhlowColumnedListView key methods

```
column:do:        column:icon:         column:number:
column:item:text: column:icon:weight:  column:icon:width:
```

### NeoJSONReader API

```smalltalk
"Parse a JSON string to an Array/Dictionary"
NeoJSONReader fromString: '{"key": "value"}'.

"Parse a JSON file"
NeoJSONReader fromString: '/path/to/file.json' asFileReference readStream contents.

"Stream-based"
NeoJSONReader on: someReadStream.
```

### LeDatabase / LeLocalStore: Lepiter loading from local path

`LeLocalStore` is present with `forJsonV4` class method and `localRoot:` instance method. The load mechanism for opening a local `.lepiter` directory is:

```smalltalk
| store db |
store := LeLocalStore forJsonV4.
store localRoot: '/path/to/lepiter-directory' asFileReference.
"store pagesFromStore loads the page files"
```

However, the full flow from `LeLocalStore` → `LeDatabase` requires the prototype ticket to verify — `pagesFromStore` exists on `LeLocalStore` but how it integrates with `LeDatabase` is not confirmed headlessly. For Phase 1, the simpler approach may be to load JSON directly with `NeoJSONReader` without using the Lepiter store mechanism at all.

### Key surprises / gotchas

1. `Transcript nl` does not work in headless mode — use `String lf` for all newlines.
2. `Smalltalk exit: 0` returns code 1 in this image; use `Smalltalk snapshot: false andQuit: true` instead.
3. `GtPhlowDeclarativeView` is absent — do not reference it.
4. The `eval` subcommand does not exist in the CLI — only script file arguments work.
5. Image startup adds 15–20 seconds of overhead per invocation — batch all checks into one script where possible.
