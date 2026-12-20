package distrokind

// validate.go — the `validate` row of the `source` kind word: D-VAL-19, the one rule DESIGN §12.4
// assigns to a kind word this plugin serves.
import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// Validate answers the `validate` row for the `source` word. The input is #NodeInput: the node
// (its identity and body) and `reference`, the whole linked node table of the load, each node's
// kind and defaults-resolved value. The reply is #ValidateOutput — diagnostics only, the body is
// never mutated (§12.2).
//
// The one rule: D-VAL-19 — a source that a box, `pod`, `vm` or `agent` starts from names an `os` (D-SRC-2);
// only a volume (`pull: {source: …}`) may start from a source without one. A `distro` or `os` word
// owns no rule, so a validate call naming them is refused.
func (server) Validate(_ context.Context, in *proto.ValidateInput) (*proto.ValidateOutput, error) {
	word, err := servedWord(in.GetHeaderJson())
	if err != nil {
		return nil, err
	}
	if word != "source" {
		return nil, fmt.Errorf("%s kind: no rule of DESIGN §12.4 is assigned to the %q word; validate is the source word's", word, word)
	}
	var node spec.NodeInput
	if len(in.GetValidate()) > 0 {
		if err := json.Unmarshal(in.GetValidate(), &node); err != nil {
			return nil, fmt.Errorf("source kind: decode node: %w", err)
		}
	}
	reply, err := json.Marshal(struct {
		Diagnostic []spec.Diagnostic `json:"diagnostic"`
	}{Diagnostic: sourceDiagnostics(node)})
	if err != nil {
		return nil, fmt.Errorf("source kind: marshal reply: %w", err)
	}
	return &proto.ValidateOutput{Validate: reply}, nil
}

// sourceDiagnostics returns D-VAL-19's diagnostics for one source node.
func sourceDiagnostics(node spec.NodeInput) []spec.Diagnostic {
	if _, hasOS := node.Body["os"]; hasOS {
		return nil
	}
	// No `os`: every box, pod, vm or agent of the load whose `from:` is this source is a violation. A
	// volume's pull names its source another way and is the admitted case.
	var starters []string
	for ref, r := range node.Reference {
		switch string(r.Kind) {
		case "box", "pod", "vm", "agent":
			if from, _ := r.Value["from"].(string); from == string(node.Identity) {
				starters = append(starters, fmt.Sprintf("%s %q", r.Kind, ref))
			}
		}
	}
	if len(starters) == 0 {
		return nil
	}
	sort.Strings(starters)
	return []spec.Diagnostic{{
		Severity: spec.SeverityError,
		Path:     "os",
		Message:  fmt.Sprintf("source %q is started from by %s and names no os: a source a box, pod, vm or agent starts from names an os (D-VAL-19)", node.Identity, strings.Join(starters, ", ")),
	}}
}
