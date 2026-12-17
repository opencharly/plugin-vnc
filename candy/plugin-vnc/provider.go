package vnc

import (
	"context"

	"github.com/opencharly/plugin-vnc/candy/plugin-vnc/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

// provider.go is the vnc verb provider for the compiled-in kit contract — charly
// dispatches a `vnc:` check step to RunVerb with the live CheckContext and the step's
// typed plugin_input (params.VncInput). The verb owns the observation: it resolves the
// RFB endpoint, dispatches the method, and returns what it observed; the runner judges
// the step's exit_status/stdout/stderr matchers (D-ROLE-5) and the screenshot artifact
// validators run on the produced artifact.

// vncEndpoint is the dialable RFB endpoint the plugin builds from the addr the generic
// VM-graphics reverse-leg (cc.ResolveGraphicsEndpoint) returns for the deployment's VNC
// display. Addr is the host-reachable "host:port" the plugin dials over TCP (a container's
// published 5900, or a VM's host-bridged/forwarded RFB address — the host bridges any UNIX
// socket, so the plugin always gets TCP); Password is the resolved VNC ticket ("" = no auth).
type vncEndpoint struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
}

type verb struct{}

// Reserved returns the verb word (verb:vnc).
func (verb) Reserved() string { return "vnc" }

// RunVerb runs one `vnc:` operation. It decodes the typed plugin input (params.VncInput)
// from the step's map input, resolves the dialable RFB endpoint through
// cc.ResolveGraphicsEndpoint (the host owns the venue/podman/libvirt resolution + any
// bridge/SSH tunnel), dispatches the method, and returns the observation for the runner to
// judge.
//
// The released #CheckOutput (D-ROLE-5) carries no skip status: an unavailable deployment
// (box mode, no VNC device, no endpoint) fails naming the reason. The signed skip
// mechanisms are the step's authored skip_exit and its context/phase gating.
func (verb) RunVerb(ctx context.Context, cc kit.CheckContext, step *spec.Step) spec.CheckOutput {
	var in params.VncInput
	fields, ok := step.Input.(map[string]any)
	if !ok {
		if s, isScalar := step.Input.(string); isScalar {
			return kit.Failf("vnc: the scalar shorthand `vnc: %s` is retired with the typed step contract; author vnc: {method: %s}", s, s)
		}
		return kit.Failf("vnc: input must be a mapping, got %T", step.Input)
	}
	kit.DecodeInput(fields, &in)
	method := in.Method

	// Live-deployment verb: not observable under `charly check box` (no running VNC
	// server on a disposable container).
	if cc.Mode() == kit.ModeBox {
		return kit.Failf("vnc: %s requires a running deployment (not observable under charly check box)", method)
	}
	// Resolve the dialable RFB endpoint via the GENERIC VM-graphics reverse-leg
	// (cc.ResolveGraphicsEndpoint) — the host owns the venue/podman/libvirt resolution + any
	// bridge/SSH tunnel + the credential-store password, venue-aware (container 5900 or VM
	// <graphics type='vnc'>).
	ge, err := cc.ResolveGraphicsEndpoint(ctx, "vnc")
	if err != nil {
		return kit.Failf("vnc: %s: %v", method, err)
	}
	// A VM that declares no VNC display device.
	if ge.Skip {
		return kit.Failf("vnc %s — N/A: %s", method, ge.SkipMessage)
	}
	// No live deployment context (no-box) → the endpoint is unresolved.
	if ge.Addr == "" {
		return kit.Failf("vnc: %s has no resolved VNC endpoint (box=%q)", method, cc.Box())
	}
	ep := &vncEndpoint{Addr: ge.Addr, Password: ge.Password}

	out, runErr := dispatch(ep, step, &in)

	// The shared observation: screenshot writes an artifact, so its artifact
	// validators run here; the step's stdout/stderr/exit_status matchers are judged
	// by the runner (D-ROLE-5).
	return sdk.Observation(out, runErr, step, method == "screenshot")
}
