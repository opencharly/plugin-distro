package schema

// os.cue — the `os:` kind's authored body IS the contract's #Os.
//
// It shares every inner shape with `distro:` (a `bootstrap:` or a `format:` block means the same
// thing on both) because both are the contract's shapes, imported here rather than copied
// (D-SCH-2, D-PAT-2).

import "github.com/opencharly/spec/schema"

// #OsInput — the `os:` node's body, under the contract's own definition.
#OsInput: schema.#Os
