// Package distrokind is charly's `distro` plugin KIND: the kind words `distro`, `os` and
// `source`, served over the method table. Each word's `resolve` row returns the node's resolved
// value — the word's own canonical schema document — and its digest. Usable COMPILED-IN
// (NewServer via plugins_generated.go) OR served OUT-OF-PROCESS by the cmd/serve shim.
package distrokind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its THREE kind
// capabilities and its self-contained CUE schema, via sdk.NewMeta → BuildCapabilities.
//
// TWO WORDS, ONE VOCABULARY. `distro:` is the build vocabulary a box declares; `os:` is the
// OPERATING SYSTEM a source names (DESIGN.cue:284, D-SRC-2). They share every inner shape —
// a `bootstrap:` or `format:` block means the same thing on both — and differ only in what
// an os must say about itself: description, family, package_manager, init. Serving both from
// one plugin is what keeps the two from becoming two vocabularies, which is the R2 debt
// opencharly/opencharly#1200 records.
//
// The word is not implied by the plugin: a multi-word provider learns it from the call
// header's registry key (see servedWord), which is why serving a second kind needs a case
// there and not only a row here.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta([]sdk.ProvidedCapability{
		{Class: "kind", Word: "distro", InputDef: "#DistroInput"},
		{Class: "kind", Word: "os", InputDef: "#OsInput"},
		// Only the source word owns a rule DESIGN §12.4 assigns to a kind (D-VAL-19): distro and os
		// own none, so they do not advertise the row (D-ROLE-1).
		{Class: "kind", Word: "source", InputDef: "#SourceInput", Validates: true},
	},
		schemaFS)
}

// server serves the rows of the `kind` role this plugin provides. sdk.Meta answers `describe`
// (the capabilities this candy declares, the CUE source that validates each word's input and its
// declared plugin requirements) and embeds pb.UnimplementedCharlyServer, so every row this plugin
// does not serve refuses loudly instead of panicking.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor a per-plugin cmd/serve passes to
// transport.Main, and the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` row for the words this candy declares. The host sends one node —
// its identity, its body under the kind's schema with its defaults already applied, and its
// linked references — plus the call header, whose `key` is the registry key `<role>:<word>` that
// names which of the three words this call is for.
//
// The reply is `{value, digest}` (DESIGN.cue, #ResolveOutput): the node's resolved value is the
// word's own schema document, canonicalised by round-tripping it through the word's Go type so a
// key the schema does not carry cannot survive, and the digest is the sha256 content address of
// the value exactly as it travels. The word decides the Go type, because an `os` body carries
// five fields a `distro` body does not and decoding it into spec.Distro would silently drop
// them.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	word, err := servedWord(in.GetHeaderJson())
	if err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetResolve()) > 0 {
		if err := json.Unmarshal(in.GetResolve(), &node); err != nil {
			return nil, fmt.Errorf("%s kind: decode node: %w", word, err)
		}
	}
	value, err := resolvedValue(word, node.Body)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	// The value travels inside #ResolveOutput as an opaque object, and the digest is the sha256 of
	// exactly the bytes it occupies there: encoding/json sorts a map's keys, so the value's own
	// marshal and its bytes inside the reply are the same.
	var carried spec.Opaque
	if err := json.Unmarshal(raw, &carried); err != nil {
		return nil, fmt.Errorf("%s kind: decode resolved value: %w", word, err)
	}
	valueBytes, err := json.Marshal(carried)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	digest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		return nil, fmt.Errorf("%s kind: digest resolved value: %w", word, err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: carried, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal reply: %w", word, err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// resolvedValue decodes an authored body into the word's own type and returns it as that type,
// so the caller marshals the canonical form of the word's schema.
//
// TWO WORDS, TWO TYPES. An `os` body carries the five fields a distro body does not, so
// unmarshalling it into spec.Distro would silently drop them and hand the host back less than
// its own gate validated. spec.Source is a map because the contract's #Source is an S4 union and
// a union has no single Go struct; a map is safe here precisely because it keeps every key, so
// no origin's fields can be dropped — the gate (#SourceInput) is what rejects a malformed body.
func resolvedValue(word string, body spec.Opaque) (any, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal body: %w", word, err)
	}
	switch word {
	case "distro":
		return decodeAs[spec.Distro](word, raw)
	case "os":
		return decodeAs[spec.Os](word, raw)
	case "source":
		return decodeAs[spec.Source](word, raw)
	}
	return nil, fmt.Errorf("distro kind: the call names no word this plugin serves (%q)", word)
}

// decodeAs is one decode for every word: the words differ ONLY by type, so writing the decode
// three times invites exactly the drift this plugin's parity tests exist to catch — one arm
// gaining a step the others lack. The word is threaded through for the error prefix only.
func decodeAs[T any](word string, raw []byte) (T, error) {
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, fmt.Errorf("%s kind: decode body: %w", word, err)
	}
	return v, nil
}

// servedWord reads the call header's registry key and returns its word. The header is JSON on the
// wire (`{call_id, key, deadline, grace}`); sdk keeps its own decoded copy unexported, so the
// plugin decodes the bytes it was sent.
func servedWord(headerJSON []byte) (string, error) {
	var h struct {
		Key string `json:"key"`
	}
	if len(headerJSON) > 0 {
		if err := json.Unmarshal(headerJSON, &h); err != nil {
			return "", fmt.Errorf("distro kind: decode call header: %w", err)
		}
	}
	role, word, ok := strings.Cut(h.Key, ":")
	if !ok || role != "kind" {
		return "", fmt.Errorf("distro kind: the call's key %q is not a kind key (<role>:<word>)", h.Key)
	}
	switch word {
	case "distro", "os", "source":
		return word, nil
	}
	return "", fmt.Errorf("distro kind: the call names no word this plugin serves (header key %q)", h.Key)
}

// CLIMain is this plugin's command mode: a KIND serves rows over the method-table service and has
// no command of its own, so it refuses loudly rather than reporting success for work it never
// did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-distro: no command mode (asked with %v); a kind serves the `resolve` row\n", args)
	return 2
}
