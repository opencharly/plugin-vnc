// The `vnc` plugin's OWN CUE schema — the typed plugin_input for the `vnc`
// RFB/VNC check verb. It is the SINGLE SOURCE for this plugin's params, used two
// ways:
//
//  1. GENERATE the Go param struct — `cue exp gengotypes` (the schema→Go pipeline
//     wraps this under a `package params` header) emits ../params/cue_types_gen.go,
//     so the verb decodes plugin_input into a TYPED struct, never a hand-parsed map.
//  2. VALIDATE authored input AT RUNTIME — the plugin serves this source over the
//     Describe channel; the host splices it onto the base (base ++ plugin) and
//     validates every authored `vnc:` step's input against #VncInput.
//
// Every vnc-exclusive modifier lives HERE — the method enum is this def's `method`
// field, so the raw RFB sub-method is `http_method` (the input's `method` key is
// the VERB method). The shared step modifiers (id, run_as, timeout, exit_status,
// stdout, stderr) stay on the step.
//
// SELF-CONTAINED: it references NO base def, so it compiles standalone
// (gengotypes + the load-gate compile) AND splices onto the base (base ++ plugin
// is a def-name collision check, not a base-reference resolver).

// _vncMethod — the vnc operations, one row per method word (D-PAT-1: the method
// enum is derived from this table, never written out alternative by alternative).
_vncMethod: {
	status:     {}
	screenshot: {}
	click:      {}
	mouse:      {}
	type:       {}
	key:        {}
	rfb:        {}
} @vocab(vnc)
_vncMethodWord: [for w, _ in _vncMethod {w}]

#VncInput: {
	// method — the vnc method to dispatch; author the map form `vnc: {method: status}`.
	// The input is a mapping: a raw scalar (`vnc: status`) is rejected.
	method: or(_vncMethodWord)
	// x / y — desktop-absolute coordinates (click/mouse).
	x?: int @go(,type=int)
	y?: int @go(,type=int)
	// button — the mouse button for click (left/right/middle; default left).
	button?: string
	// text — the text `type` types.
	text?: string
	// key — the named key `key` presses.
	key?: string @go(KeyName)
	// http_method — the raw RFB sub-method `rfb` sends (key/pointer/cut-text/
	// fbupdate-request (`method` here is the VERB method), as cdp's `raw` does.
	http_method?: string @go(HttpMethod)
	// params — the JSON params blob `rfb` passes to the sub-method.
	params?: string
	// artifact — the host path `screenshot` writes the PNG to.
	artifact?: string
	// artifact_min_bytes / artifact_min_dimensions / artifact_not_uniform /
	// artifact_contains_text — the post-run artifact-reality assertions
	// (sdk.RunArtifactValidators). `artifact_contains_text` is OCR: the shared
	// implementation reads the text out of the PNG with tesseract ON THE HOST (so the
	// engine and its language data are a host prerequisite of any bed that authors it),
	// which is what lets a `vnc: screenshot` assert what the STREAMED DESKTOP shows
	// rather than only that a file exists and is not uniform.
	artifact_min_bytes?:      int & >=0                    @go(ArtifactMinBytes,type=int)
	artifact_min_dimensions?: string & =~"^[0-9]+x[0-9]+$" @go(ArtifactMinDimensions)
	artifact_not_uniform?:    bool                         @go(ArtifactNotUniform)
	artifact_contains_text?:  string                       @go(ArtifactContainsText)
}
