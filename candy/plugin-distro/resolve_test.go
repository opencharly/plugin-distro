package distrokind

// resolve_test.go — the dispatch half of serving THREE kind words from one plugin.
//
// The host dispatches kind-blindly and hands over a body it has ALREADY validated as complete,
// so the plugin's `resolve` row must answer every word it advertises. The failure this file
// makes loud is the one nothing else would notice: routing an `os:` or `source:` body into the
// `distro` type truncates it, and the host gets back less than it just validated.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// resolveCall frames one `resolve` call the way the transport does: the node as #NodeInput JSON
// and the call header whose registry key names the word. It returns the value exactly as it
// travels and the digest beside it.
func resolveCall(t *testing.T, key, body string) (json.RawMessage, string, error) {
	t.Helper()
	var carried any
	if err := json.Unmarshal([]byte(body), &carried); err != nil {
		t.Fatalf("decoding the fixture body: %v", err)
	}
	node, err := json.Marshal(map[string]any{"identity": "fixture", "body": carried})
	if err != nil {
		t.Fatalf("encoding the node: %v", err)
	}
	header := []byte(`{"call_id":"test-call","key":"` + key + `","deadline":"1m","grace":"10s"}`)

	reply, err := NewServer().Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: header})
	if err != nil {
		return nil, "", err
	}
	var got struct {
		Value  json.RawMessage `json:"value"`
		Digest string          `json:"digest"`
	}
	if err := json.Unmarshal(reply.GetResolve(), &got); err != nil {
		t.Fatalf("decoding the reply: %v", err)
	}
	return got.Value, got.Digest, nil
}

// mustResolve is resolveCall for the calls the table expects to succeed, decoding the value into
// a key/value map so a field can be asserted by name.
func mustResolve(t *testing.T, key, body string) map[string]any {
	t.Helper()
	raw, _, err := resolveCall(t, key, body)
	if err != nil {
		t.Fatalf("resolve %s: %v", key, err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decoding the value: %v", err)
	}
	return got
}

// TestResolveDistroKeepsEveryAuthoredField is the guard against a resolver that accepts a field
// everywhere and then loses it on the way out. A field that validates and then reaches the
// consumer as its zero value is this table's subject: every field of the distro schema is
// authored here, and one that does not come back fails by name.
func TestResolveDistroKeepsEveryAuthoredField(t *testing.T) {
	// Every field set to something non-zero and distinguishable.
	const body = `{
		"inherits": "arch",
		"inherit_packages": true,
		"version": "42",
		"bootstrap": {"install_cmd": "pacman -S"},
		"workaround": ["no-check-certificate"],
		"format": {"pac": {"install_cmd": "pacman -S"}},
		"base_user": {"name": "user", "uid": 1000, "gid": 1000, "home": "/home/user"},
		"pacstrap": {"base_package": ["base"]},
		"debootstrap": {"suite": "trixie"},
		"bootloader": {"install_template": "echo install"},
		"disk_layout": {"esp_mount_point": "/boot"},
		"installer": {"volume_id": "cidata", "file": [{"path": "answers.json", "content": "{}"}]},
		"dnf": {"install_cmd": "dnf install"}
	}`
	got := mustResolve(t, "kind:distro", body)

	for _, field := range []string{"inherits", "inherit_packages", "version", "bootstrap", "workaround",
		"format", "base_user", "pacstrap", "debootstrap", "bootloader", "disk_layout", "installer", "dnf"} {
		if _, ok := got[field]; !ok {
			t.Errorf("resolve for \"distro\" dropped %q — it was authored and validated, so the "+
				"consumer receives nil and takes its default path", field)
		}
	}

	// The two the drop bit hardest, asserted by value rather than by presence.
	layout, ok := got["disk_layout"].(map[string]any)
	if !ok || layout["esp_mount_point"] != "/boot" {
		t.Fatalf("disk_layout did not survive resolve intact: %v", got["disk_layout"])
	}
	installer, ok := got["installer"].(map[string]any)
	if !ok {
		t.Fatalf("installer did not survive resolve: %v", got["installer"])
	}
	files, ok := installer["file"].([]any)
	if !ok || len(files) != 1 || files[0].(map[string]any)["content"] != "{}" {
		t.Fatalf("installer files did not survive resolve: %v", installer["file"])
	}
}

// TestResolveDistroGainsNoOsField is the other half of serving two words from one type pool: a
// `distro:` body carries none of the five os-only fields, so a distro that came back claiming
// to be an os would be the wrong arm decoding it.
func TestResolveDistroGainsNoOsField(t *testing.T) {
	got := mustResolve(t, "kind:distro", `{"inherits": "fedora", "version": "43"}`)

	if got["inherits"] != "fedora" {
		t.Errorf("inherits = %v, want \"fedora\" — the distro word stopped round-tripping", got["inherits"])
	}
	for _, field := range []string{"description", "family", "package_manager", "init", "boot"} {
		if _, ok := got[field]; ok {
			t.Errorf("resolve for \"distro\" returned %q — that is an os field, so the call was "+
				"routed into the wrong arm", field)
		}
	}
}

// osBody is a complete authored `os:` node: the five fields an os has and a distro does not, plus
// two from the shared build vocabulary so a decode that dropped the SHARED half would show too.
const osBody = `{
	"description": "Fedora 43",
	"family": "fedora",
	"package_manager": "dnf",
	"init": {"system": "systemd", "container": "systemd"},
	"boot": {"firmware": "uefi"}
}`

// TestResolveOsKeepsTheOsOnlyFields proves the os arm decodes into spec.Os and returns every
// field, not just the ones spec.Distro happens to share.
func TestResolveOsKeepsTheOsOnlyFields(t *testing.T) {
	got := mustResolve(t, "kind:os", osBody)

	for _, field := range []string{"description", "family", "package_manager", "init", "boot"} {
		if _, ok := got[field]; !ok {
			t.Errorf("resolve for \"os\" dropped %q — the body was decoded into a type that does "+
				"not carry it, so the host gets back less than it validated", field)
		}
	}
	// The values, not just the keys: a decode that kept the key and lost the value would pass a
	// keys-only assertion.
	if got["package_manager"] != "dnf" {
		t.Errorf("package_manager = %v, want \"dnf\"", got["package_manager"])
	}
	if got["family"] != "fedora" {
		t.Errorf("family = %v, want \"fedora\"", got["family"])
	}
}

// sourceBody is a complete authored `source:` node — the `oci` origin, which is the one that
// needs no download and no builder, plus the two fields every origin carries.
const sourceBody = `{
	"oci": "quay.io/archlinux/archlinux:base-20260719.0.558306",
	"description": "Arch base image",
	"os": "arch"
}`

// TestResolveSourceKeepsSourceOrigins proves the source arm round-trips an authored body.
//
// spec.Source is `map[string]any` because the contract's #Source is an S4 union and a union has
// no single Go struct. That is safe HERE — a map keeps every key, so no origin's fields can be
// dropped — but it is only safe if the arm actually routes the word to that type instead of
// falling through to spec.Distro, which knows nothing of `oci`/`disk`/`iso`.
func TestResolveSourceKeepsSourceOrigins(t *testing.T) {
	got := mustResolve(t, "kind:source", sourceBody)

	for _, field := range []string{"oci", "description", "os"} {
		if _, ok := got[field]; !ok {
			t.Errorf("resolve for \"source\" dropped %q — the body was routed to a type that does "+
				"not carry it", field)
		}
	}
	if got["os"] != "arch" {
		t.Errorf("os = %v, want \"arch\" — D-SRC-2 makes it the field the origin is resolved against",
			got["os"])
	}
	if _, ok := got["inherits"]; ok {
		t.Error("resolve for \"source\" returned `inherits`, a distro field — the call was routed " +
			"into the wrong arm")
	}
}

// TestResolveSourceKeepsAnUnmodelledOriginKey is the property a map buys, asserted: a key the
// contract's Go type does not name survives, because the source arm maps the body rather than
// decoding it into a struct.
func TestResolveSourceKeepsAnUnmodelledOriginKey(t *testing.T) {
	body := `{"disk": {"url": "https://example.invalid/a.qcow2", "sha256": "` + repeatHex64s() + `"}, "description": "d", "os": "arch"}`
	got := mustResolve(t, "kind:source", body)

	disk, ok := got["disk"].(map[string]any)
	if !ok {
		t.Fatalf("the disk origin did not survive resolution: %v", got["disk"])
	}
	if disk["sha256"] == nil {
		t.Error("the disk origin lost its sha256 — D-SRC-1 pins every remote origin, so dropping " +
			"it makes an unpinned source representable")
	}
}

// TestResolveDigestsTheValueItReturns pins the reply's other half: `digest` is the sha256 content
// address of the value exactly as it travels, in the `sha256:<hex>` form of #Digest.
func TestResolveDigestsTheValueItReturns(t *testing.T) {
	raw, digest, err := resolveCall(t, "kind:distro", `{"inherits": "arch"}`)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	sum := sha256.Sum256(raw)
	want := "sha256:" + hex.EncodeToString(sum[:])
	if digest != want {
		t.Errorf("digest = %q, want %q — the digest must address the value the host receives, "+
			"or two different distros can share one address", digest, want)
	}
}

// TestResolveRefusesAKeyOfAnotherRole asserts the dispatch is by role as well as by word: a key
// naming a verb, an api or no word at all is refused loudly rather than resolved as a distro.
func TestResolveRefusesAKeyOfAnotherRole(t *testing.T) {
	for _, key := range []string{"verb:check", "kind:candy", "", "distro"} {
		_, _, err := resolveCall(t, key, `{"inherits": "arch"}`)
		if err == nil {
			t.Errorf("resolve accepted the key %q — no word of this plugin's is named, so the "+
				"call cannot be answered", key)
			continue
		}
	}
}

// repeatHex64s is a sha256-shaped literal for fixtures.
func repeatHex64s() string { return strings.Repeat("a", 64) }
