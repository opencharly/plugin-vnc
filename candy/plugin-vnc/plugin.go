// Package vnc is the charly plugin serving the `vnc` RFB/VNC check verb (an importable
// root package + its own go.mod). It drives a live deployment's VNC desktop over the RFB
// protocol — status/screenshot/click/mouse/type/key/rfb — speaking RFC 6143 (the custom
// stdlib-only VNC client: VeNCrypt/TLS + ZRLE decode). The verb is a compiled-in
// kit.CheckVerbProvider: charly registers it from NewCheckVerb() and NewMeta() when the
// candy is listed in compiled_plugins.
//
// The plugin owns NO podman / venue / libvirt / port-mapping machinery — it resolves the
// deployment's VNC endpoint via the generic cc.ResolveGraphicsEndpoint reverse-leg (the host
// owns that machinery): a container's published port 5900, OR a VM's libvirt-discovered
// <graphics type='vnc'> listener bridged/tunneled to a host-reachable TCP address —
// and hands it over (plus the resolved password) via the check context, so this module
// just dials a plain "host:port" and needs no venue resolution at all.
package vnc

import (
	"embed"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the vnc verb as a kit.CheckVerbProvider for compiled-in registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:vnc + the plugin's self-contained CUE schema (via
// sdk.NewMeta → BuildCapabilities). The verb's entire authoring contract — the
// method enum + every vnc-exclusive modifier — lives in the served #VncInput
// (schema/vnc.cue), which the host splices onto the base and validates every
// authored `vnc:` step's plugin_input against.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "vnc", InputDef: "#VncInput"}},
		schemaFS,
	)
}
