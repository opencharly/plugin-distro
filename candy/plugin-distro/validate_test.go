package distrokind

// validate_test.go — the `validate` row of the `source` word: D-VAL-19, the one rule §12.4
// assigns to a kind word this plugin serves. Each rule is exercised on a rejecting and an
// accepting body; `reference` is the whole linked node table of the load, as the load stage
// defines it for #NodeInput.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

type refNode struct {
	kind  string
	value any
}

// validateCall frames one `validate` call the way the transport does: the #NodeInput as JSON and
// the call header naming the registry key. It returns the decoded diagnostics.
func validateCall(t *testing.T, key, identity string, body map[string]any, reference map[string]refNode) ([]spec.Diagnostic, error) {
	t.Helper()
	refs := map[string]any{}
	for id, n := range reference {
		refs[id] = map[string]any{"kind": n.kind, "value": n.value}
	}
	node, err := json.Marshal(map[string]any{"identity": identity, "body": body, "reference": refs})
	if err != nil {
		t.Fatalf("encoding the node: %v", err)
	}
	header := []byte(`{"call_id":"test-call","key":"` + key + `","deadline":"1m","grace":"10s"}`)
	reply, err := NewServer().Validate(context.Background(), &proto.ValidateInput{Validate: node, HeaderJson: header})
	if err != nil {
		return nil, err
	}
	var got struct {
		Diagnostic []spec.Diagnostic `json:"diagnostic"`
	}
	if err := json.Unmarshal(reply.GetValidate(), &got); err != nil {
		t.Fatalf("decoding the reply: %v", err)
	}
	return got.Diagnostic, nil
}

func sourceTestBody(fields map[string]any) map[string]any {
	body := map[string]any{"description": "a source", "oci": map[string]any{"image": "ghcr.io/opencharly/fedora:1"}}
	for k, v := range fields {
		body[k] = v
	}
	return body
}

// D-VAL-19: a source a box starts from names an os — rejecting without, accepting with.
func TestValidateSourceStartedByABoxNeedsOS(t *testing.T) {
	res := map[string]refNode{
		"mybox": {kind: "box", value: map[string]any{"from": "mysrc"}},
	}
	diags, err := validateCall(t, "kind:source", "mysrc", sourceTestBody(nil), res)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(diags) != 1 || diags[0].Severity != spec.SeverityError {
		t.Fatalf("a source a box starts from with no os must fail: %+v", diags)
	}
	for _, want := range []string{`"mysrc"`, `box "mybox"`, "os"} {
		if !strings.Contains(diags[0].Message, want) {
			t.Errorf("the diagnostic must name %q: %s", want, diags[0].Message)
		}
	}

	diags, err = validateCall(t, "kind:source", "mysrc", sourceTestBody(map[string]any{"os": "fedora-os"}), res)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("a source naming an os must pass: %+v", diags)
	}
}

// D-VAL-19 covers a pod, a vm and an agent too, not only a box.
func TestValidateSourceStartedByPodVMOrAgentNeedsOS(t *testing.T) {
	for _, kind := range []string{"pod", "vm", "agent"} {
		res := map[string]refNode{"starter": {kind: kind, value: map[string]any{"from": "mysrc"}}}
		diags, err := validateCall(t, "kind:source", "mysrc", sourceTestBody(nil), res)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		if len(diags) != 1 || !strings.Contains(diags[0].Message, kind) {
			t.Errorf("a source a %s starts from with no os must fail naming the %s: %+v", kind, kind, diags)
		}
	}
}

// D-VAL-19: only a volume may start from a source without an os.
func TestValidateSourcePulledByAVolumeNeedsNoOS(t *testing.T) {
	res := map[string]refNode{
		"data": {kind: "volume", value: map[string]any{"pull": map[string]any{"source": "mysrc"}}},
	}
	diags, err := validateCall(t, "kind:source", "mysrc", sourceTestBody(nil), res)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("a source only a volume pulls needs no os: %+v", diags)
	}
}

// A source nothing starts from may name no os.
func TestValidateUnusedSourceNeedsNoOS(t *testing.T) {
	diags, err := validateCall(t, "kind:source", "mysrc", sourceTestBody(nil), map[string]refNode{
		"other": {kind: "box", value: map[string]any{"from": "othersrc"}},
	})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("a source no node starts from needs no os: %+v", diags)
	}
}

// Only the source word owns a rule; distro and os own none, so validate refuses them.
func TestValidateRefusesWordsWithNoRule(t *testing.T) {
	for _, word := range []string{"distro", "os"} {
		_, err := validateCall(t, "kind:"+word, "x", map[string]any{"description": "d"}, nil)
		if err == nil || !strings.Contains(err.Error(), "no rule") {
			t.Errorf("validate for kind:%s must be refused, got err=%v", word, err)
		}
	}
}
