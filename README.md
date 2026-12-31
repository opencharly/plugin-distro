# plugin-distro

The kind `distro`: the build vocabulary of a distribution, from its bootstrap command to its base user.

## What it provides

- `kind:distro` — one node for one distribution's build vocabulary: the bootstrap command, the package-format templates, the base user, and the bootstrap-from-scratch and unattended-install shapes for a bootstrap VM.

## The entity

The authored body is the contract's `#Distro`, imported rather than copied (`schema/distro.cue`). Its fields include:

- `bootstrap` — the install command, the packages and the cache mounts.
- `format` — per-package-format templates (`section_field`, `uninstall_template`, `present_template`, `phase`, `validate`, `local_pkg`).
- `base_user` — the name of the account an image of the os adopts.
- `pacstrap` / `debootstrap` — bootstrap-from-scratch vocabulary.
- `bootloader` / `disk_layout` / `installer` — the on-disk and unattended-install shape for bootstrap VMs.
- `inherits` / `inherit_packages` / `version` / `workaround` / `dnf`.

## Layout

- `plugin.go` — the kind server: `NewServer()` serves the `distro` kind row over the method table.
- `schema/distro.cue` — `#Distro`, the contract's definition imported rather than copied.
- `cmd/serve/main.go` — the out-of-process entrypoint.
- `charly.yml` — the repository manifest (`repo:`, the plugin's `module:` and `provide:`).

## OpenCharly

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
