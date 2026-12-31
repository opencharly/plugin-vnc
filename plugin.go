// Package vnc is the `vnc` check verb: it drives a deployment's VNC desktop over the RFB protocol —
// status, screenshot, click, mouse, type, key and raw RFB operations — and reports what it observed,
// which core compares with what the check expects (D-ROLE-5). It speaks RFC 6143 itself (VeNCrypt/TLS
// and ZRLE decode) and reaches the desktop through the venue's display endpoint.
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for the
// copy its binary carries, and cmd/serve starts the same server as a process of its own (D-CORE-4,
// D-PROTO-3).
package vnc

import (
	"embed"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema cue.mod
var schemaFS embed.FS

// NewServer is the plugin's method-table server: the describe half naming the module and the verb's
// `check` row, and the check row serving the verb over the validated #VncCheck input.
func NewServer() pb.CharlyServer {
	d := spec.DescribeOutput{Module: "github.com/opencharly/plugin-vnc"}
	d.Method.Verb = map[string][]spec.Word{"vnc": {"check"}}
	return struct {
		*sdk.Meta
		*sdk.CheckRow
	}{sdk.NewMeta(d), sdk.NewCheckRow(verb{}, schemaFS, "schema")}
}

// NewCheckVerb returns the vnc verb as a kit.CheckVerbProvider for compiled-in registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }
