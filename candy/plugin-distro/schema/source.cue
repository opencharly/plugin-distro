package schema

// source.cue — the `source` kind's authored body IS the contract's #Source.
//
// The contract binds a source to the os it provides (§16.4) and makes its origin an S4 union of
// one arm (D-SRC-1), so importing the definition is what makes those rules the gate: a copy
// could agree today and drift tomorrow (D-SCH-2, D-PAT-2).

import "github.com/opencharly/spec/schema"

// #SourceInput — the `source:` node's body, under the contract's own definition.
#SourceInput: schema.#Source
