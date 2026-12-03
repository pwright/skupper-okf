# Start with Lepiter scripts rather than a Tonel-packaged GT library

For Phase 1, the Glamorous Toolkit views live as Smalltalk code snippets in a Lepiter notebook rather than as a properly structured Tonel package with Metacello loading. The Lepiter database location and package structure are deferred to the GT API prototype ticket.

## Considered Options

**Lepiter-first**: scripts in a notebook, evaluated interactively. No package infrastructure. Faster to iterate; defers the GT load mechanism question until it's answered by a prototype.

**Tonel package from day one**: `gt/` directory with `.class/` subdirs, `package.st`, and a Metacello baseline. Proper package infrastructure but requires verifying GT's external load mechanism before writing any code.

We chose Lepiter-first because `simon.md` is explicit that GT code must not be claimed to work unless it has been executed. Committing to a Tonel package structure before the GT API prototype has verified what APIs exist in v1.1.723 would create false confidence. The prototype ticket resolves this; a Tonel package can be introduced in Phase 2 once the API surface is confirmed.
