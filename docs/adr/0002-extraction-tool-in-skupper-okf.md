# Keep the Go extraction tool in skupper-okf, not in the Skupper source repo

The Go extractor (`tools/skupper-extractor/`) lives in this repository rather than alongside the Skupper source in `human/skupper/`. It uses `golang.org/x/tools/go/packages` to load the Skupper module by local path, with no import relationship to Skupper's own module.

## Considered Options

**Here (skupper-okf)**: analysis tooling is an external concern; Skupper's repo stays unmodified. The extractor imports `go/packages` from its own `go.mod` and passes the Skupper source path as a flag.

**Inside Skupper**: closer to the subject; can import internal types directly without loading via `go/packages`. Requires contributing to the upstream repo.

We chose to keep it here because analysis is not Skupper's concern and because `go/packages` gives sufficient access to internal types through the type-checking infrastructure without needing an import relationship. This also keeps the full pipeline (extract → model → GT) in one place.
