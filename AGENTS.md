# AGENTS.md — plugin-distro

Standalone plugin repo serving the `distro` build-vocabulary kind
(`kind:distro`). The plugin is a Go module at `candy/plugin-distro/` (module path
`github.com/opencharly/plugin-distro/candy/plugin-distro`); the root `charly.yml`
only declares `discover: candy` so the repo is a project and its candy is
scanned.

Canonical files:

- `candy/plugin-distro/charly.yml` — the `plugin-distro:` candy entity
  (`plugin:` block, `plan:` check).
- `candy/plugin-distro/plugin.go` — the kind server: the `resolve` row for the
  three kind words (the node's resolved value and its digest) and `NewServer()` /
  `NewMeta()`.
- `candy/plugin-distro/schema/distro.cue` — `#DistroInput`, the contract's
  `#Distro` imported rather than copied (D-SCH-2), with `os.cue` and
  `source.cue` the same for `#OsInput` and `#SourceInput`.
- `candy/plugin-distro/schema_compose_test.go` — the control the imported
  schema needs: the served schema composes against the contract, each gate def
  accepts a contract-shaped body and refuses one the contract refuses.
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-build:build` — the build vocabulary (`distro:` / `builder:` / `init:`),
  the `base_user:` declaration, and the per-distro bootstrap/format templates.
  Load before changing the kind's decoded fields. This candy carries no `skill:`
  entity of its own; the gap is tracked in
  [opencharly/opencharly#291](https://github.com/opencharly/opencharly/issues/291).
- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:`
  block, the `kind` provider class, the per-plugin CUE-schema contract. Load
  before touching the provider or schema.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-distro/` — compile the plugin module.
- `go test ./...` in `candy/plugin-distro/` — the plugin's Go tests (the resolve
  parity + schema parity seams).
- `charly box validate` at the repo root — the structural check (the candy +
  `plugin:` block, CUE schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check
  `validate / validate`, defined in `opencharly/.github`); this repo has **no**
  per-repo candy gate.
- The changed path is exercised by any box/deploy composing a `distro:` node.

## Modify this repo

- Edit the `plugin-distro:` candy entity, the Go source, and the schema
  **together**; the schema imports the contract's definitions and adds none, so
  a shape change is a module-pin change here.
- The entity name is the node KEY, never a body field.

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on
  PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and
  body, at its CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in
  `opencharly/opencharly` and `charly/AGENTS.md` in the charly repo. Do not
  restate its rules here.
