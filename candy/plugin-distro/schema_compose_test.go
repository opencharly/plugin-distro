package distrokind

// schema_compose_test.go — the control the imported schema needs, and the one the deleted
// parity tests existed for a reason no longer: with the contract's definitions imported, there
// is no copy to compare field by field, so what must be proven is that the served schema
// composes with the contract and that the authored bodies it gates behave as the contract says.

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

// composedServedSchema is the value a host reaches when it composes this plugin's served schema
// with the contract — the same compose the params generator uses, offline. The context it was
// built in is returned too, so every fixture is compiled in the SAME context as the composed
// value: one context per test, no cross-context unification.
func composedServedSchema(t *testing.T) (cue.Value, *cue.Context) {
	t.Helper()
	ctx := cuecontext.New()
	v, err := schemacompose.ServedSchema(ctx, schemaFS, "schema")
	if err != nil {
		t.Fatalf("compose the served schema against the contract: %v", err)
	}
	return v, ctx
}

// TestServedSchemaImportsTheContract proves the three gate defs exist in the composed schema and
// that each one accepts a document written to the contract's shape and refuses one that is not.
func TestServedSchemaImportsTheContract(t *testing.T) {
	schema, ctx := composedServedSchema(t)

	cases := []struct {
		def     string
		accepts string
		refuses string
		why     string
	}{
		{
			def:     "#DistroInput",
			accepts: `{inherits: "arch", version: "43", base_user: "builder", bootstrap: {install_cmd: "pacman -S"}}`,
			refuses: `{base_user: 1000}`,
			why:     "the contract's #Name is a user name, not the struct this plugin used to copy",
		},
		{
			def:     "#OsInput",
			accepts: `{description: "Fedora 43", family: "fedora", package_manager: "dnf", init: {system: "systemd", container: "systemd"}, boot: {firmware: "uefi"}}`,
			refuses: `{description: "d", family: "f", package_manager: "dnf", init: {system: "s", container: "c"}, boot: {kernel: "/vmlinuz"}}`,
			why:     "the contract retired the microVM boot keys, and the imported #Boot no longer admits them",
		},
		{
			def:     "#SourceInput",
			accepts: `{oci: "quay.io/archlinux/archlinux:base-20260719.0.558306", description: "Arch base image", os: "arch"}`,
			refuses: `{oci: "quay.io/a/b:t", disk: {url: "https://e.invalid/a.qcow2", sha256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}, description: "d", os: "arch"}`,
			why:     "D-SRC-1 is exactly one origin, and the contract's S4 union is what makes two unrepresentable",
		},
	}

	for _, tc := range cases {
		t.Run(tc.def, func(t *testing.T) {
			def := schema.LookupPath(cue.ParsePath(tc.def))
			if err := def.Err(); err != nil {
				t.Fatalf("%s is not defined in the composed schema: %v", tc.def, err)
			}
			good := ctx.CompileString(tc.accepts)
			if err := def.Unify(good).Validate(cue.Concrete(true)); err != nil {
				t.Errorf("%s refused a body the contract admits: %v", tc.def, err)
			}
			bad := ctx.CompileString(tc.refuses)
			if err := def.Unify(bad).Validate(cue.Concrete(true)); err == nil {
				t.Errorf("%s accepted a body the contract refuses — %s", tc.def, tc.why)
			}
		})
	}
}
