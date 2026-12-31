// Package distro serves the kind `distro`: the build vocabulary of a distribution — the bootstrap
// command, the per-format templates, the base user and the bootstrap-from-scratch shapes. Its rules
// are all in the schema, so it has no `validate` of its own (D-ROLE-1).
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package distro

import (
	"embed"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

//go:embed schema cue.mod
var schema embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewKindServer("github.com/opencharly/plugin-distro", schema, "schema", map[string]sdk.KindRules{"distro": nil})
}
