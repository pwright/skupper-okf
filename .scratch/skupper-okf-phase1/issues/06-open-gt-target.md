<!-- wayfinder:grilling -->
Type: grilling
Status: resolved
Assigned: claude

# open-gt Justfile Target

## Question

What should the `just open-gt` target do, and what exact command should it run?

The prototype registered the Lepiter database via `register-db.st` (a one-time setup using `LeLogicalDatabaseProperties`). After that registration, the database appears in GT's green-dot switcher on startup. The spec needs to commit to what `open-gt` does so the implementing agent can write the Justfile target.

Decide:

1. **Scope**: Should `just open-gt` only launch the GT application (assuming the database is already registered), or should it also run the `register-db.st` registration step if needed?

2. **Registration coupling**: Should registration be a separate `just register-gt` target that `open-gt` depends on, or is one-time manual registration acceptable (and `open-gt` just launches)?

3. **Launch command**: The GT application is at `~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/`. What is the correct binary and any flags? (The CLI binary is `bin/GlamorousToolkit-cli`; the interactive UI binary is likely `bin/GlamorousToolkit` or similar — this needs to be confirmed and committed to.)

4. **Page targeting**: Should `open-gt` open GT at the root (user navigates to the database manually), or should it somehow pass a target page? (GT's CLI does support `--no-quit` with a script, but the interactive UI typically just opens to wherever it was last.)

## Answer

**Binary confirmed**: `~/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723/bin/GlamorousToolkit` is the interactive UI launcher (distinct from `GlamorousToolkit-cli`).

**Justfile variable**: Define `gt_dir := env("GT_DIR", env("HOME") + "/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723")` at the top of the justfile so the path is overridable without editing target bodies.

**Two targets**:

```just
gt_dir := env_var_or_default("GT_DIR", env_var("HOME") + "/Downloads/GlamorousToolkit-Linux-x86_64-v1.1.723")

# Register the Skupper OKF Lepiter database with GT (one-time setup per developer; restart GT after)
register-gt:
    {{gt_dir}}/bin/GlamorousToolkit-cli -- .scratch/skupper-okf-phase1/assets/gt-prototype/register-db.st

# Open Glamorous Toolkit UI (run `just register-gt` once first)
open-gt:
    {{gt_dir}}/bin/GlamorousToolkit
```

**Registration**: Not a dependency of `open-gt`. Developer runs `just register-gt` once, restarts GT, then uses `just open-gt` going forward. Database persists across GT restarts once registered.

**Launch target**: Root GT. User navigates to the Skupper OKF database via the green-dot database switcher. No page-targeting flags needed.
