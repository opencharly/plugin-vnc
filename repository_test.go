package vnc

import (
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestTheRepositorySaysWhatThePluginDescribes(t *testing.T) {
	plugintest.Repository(t, plugintest.Start(t, "./cmd/serve", nil))
}

func TestTheVerbHoldsItsInputToTheSchema(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	_, failed := plugintest.Check(t.Context(), t, plugin, "vnc", spec.Opaque{"method": "open"}, nil)
	if !strings.Contains(failed, "invalid") {
		t.Errorf("a vnc check with an unknown method ended with %q, want an invalid input error", failed)
	}
}
