# plugin-vnc

The check verb `vnc`: drives a deployment's VNC desktop over the RFB protocol — status, screenshot, click,
mouse, type, key and raw RFB operations — and reports what it saw, which core compares with what the check
expects.

## What it provides

- `verb:vnc` — the `vnc:` check verb with the methods `status`, `screenshot`, `click`, `mouse`, `type`, `key`
  and `rfb`.

## Use it

Author a `vnc:` check in a plan of a deployment with a VNC display:

```yaml
- check: the VNC server is up
  id: vnc-status
  vnc: {method: status}
  stdout: [{contains: ok}]
```

The verb speaks RFC 6143 itself (VeNCrypt/TLS and ZRLE decode) and reaches the desktop through the venue's
display endpoint, which core resolves. Author the map form (`vnc: {method: status}`); a raw scalar is
rejected. A `vnc:` check on a deployment with no VNC device fails naming the reason rather than skipping
(`#CheckOutput` carries no skip status, D-ROLE-5).

## Layout

- `plugin.go` — the method-table server: `NewServer()` serves the verb's `check` row over `#VncCheck`.
- `provider.go` / `methods.go` — the verb and its method dispatcher; `vnc_client.go` is the RFB client.
- `schema/vnc.cue` — `#VncCheck`, the verb's authored input; `params/cue_types_gen.go` is generated from it.
- `cmd/serve/main.go` — the out-of-process entrypoint.
- `charly.yml` — the repository manifest (`repo:`, the plugin's `module:` and `provide:`).

## OpenCharly

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
