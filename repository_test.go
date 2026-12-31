package distro

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestTheRepositorySaysWhatThePluginDescribes(t *testing.T) {
	plugintest.Repository(t, plugintest.Start(t, "./cmd/serve", nil))
}

func TestADistroResolvesToWhatItsAuthorWrote(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	body := spec.Opaque{"inherits": "arch", "version": "42", "base_user": "user"}
	got, failed := plugintest.Resolve(t.Context(), t, plugin, "distro", spec.NodeInput{Identity: "omarchy", Body: body, Reference: map[string]spec.Resolved{}})
	if failed != "" || got.Value["inherits"] != "arch" || got.Digest == "" {
		t.Errorf("%+v, %q", got, failed)
	}
	bad := spec.Opaque{"version": "not-a-version"}
	if got, failed := plugintest.Resolve(t.Context(), t, plugin, "distro", spec.NodeInput{Identity: "omarchy", Body: bad, Reference: map[string]spec.Resolved{}}); failed == "" {
		t.Errorf("a distro with a version that is no version resolved to %+v", got)
	}
}
