package vnc

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

// fakeCC is a fake kit.CheckContext exercising RunVerb's venue and graphics-endpoint legs.
type fakeCC struct {
	mode kit.RunMode
	ge   kit.GraphicsEndpoint
	box  string
}

func (c *fakeCC) Exec() kit.Executor { return nil }
func (c *fakeCC) Mode() kit.RunMode  { return c.mode }
func (c *fakeCC) HTTPDo(context.Context, kit.HTTPRequest) (kit.HTTPResponse, error) {
	return kit.HTTPResponse{}, nil
}
func (c *fakeCC) ResolveEndpoint(context.Context, int) (string, error) { return "", nil }
func (c *fakeCC) ResolveGraphicsEndpoint(context.Context, string) (kit.GraphicsEndpoint, error) {
	return c.ge, nil
}
func (c *fakeCC) ResolveImageLabel(context.Context, string) (string, error) { return "", nil }
func (c *fakeCC) DialTimeout() time.Duration                                { return 3 * time.Second }
func (c *fakeCC) Box() string                                               { return c.box }
func (c *fakeCC) Instance() string                                          { return "" }
func (c *fakeCC) Distros() []string                                         { return nil }
func (c *fakeCC) AddBackground(int)                                         {}
func (c *fakeCC) InvokeProvider(context.Context, string, string, string, []byte, []byte) ([]byte, error) {
	return nil, nil
}

func runVerb(t *testing.T, c *fakeCC, in map[string]any) spec.CheckOutput {
	t.Helper()
	return NewCheckVerb().RunVerb(context.Background(), c, &spec.Step{Input: in})
}

func solidRGBA(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestRunVerbStatusAgainstRealRfbServer(t *testing.T) {
	img := solidRGBA(32, 24, color.RGBA{R: 90, G: 140, B: 200, A: 255})
	srv := newRfbServerStub(t, 32, 24, img)
	defer srv.Close()

	out := runVerb(t, &fakeCC{mode: kit.ModeLive, ge: kit.GraphicsEndpoint{Addr: srv.addr}}, map[string]any{"method": "status"})
	if out.ExitStatus != 0 || out.Stderr != "" {
		t.Fatalf("status failed: exit=%d stderr=%q", out.ExitStatus, out.Stderr)
	}
	if !strings.Contains(out.Stdout, "VNC:        ok") || !strings.Contains(out.Stdout, "resolution: 32x24") {
		t.Fatalf("unexpected status output: %q", out.Stdout)
	}
}

func TestRunVerbScreenshotWritesArtifact(t *testing.T) {
	img := solidRGBA(16, 12, color.RGBA{R: 20, G: 200, B: 40, A: 255})
	srv := newRfbServerStub(t, 16, 12, img)
	defer srv.Close()

	artifact := filepath.Join(t.TempDir(), "shot.png")
	out := runVerb(t, &fakeCC{mode: kit.ModeLive, ge: kit.GraphicsEndpoint{Addr: srv.addr}},
		map[string]any{"method": "screenshot", "artifact": artifact, "artifact_min_bytes": 10})
	if out.ExitStatus != 0 || out.Stderr != "" {
		t.Fatalf("screenshot failed: exit=%d stderr=%q", out.ExitStatus, out.Stderr)
	}
	st, err := os.Stat(artifact)
	if err != nil || st.Size() == 0 {
		t.Fatalf("screenshot artifact not written: stat=%v err=%v", st, err)
	}
}

func TestRunVerbNoEndpointFails(t *testing.T) {
	out := runVerb(t, &fakeCC{mode: kit.ModeLive, box: "check-x"}, map[string]any{"method": "status"})
	if out.ExitStatus == 0 || !strings.Contains(out.Stderr, "no resolved VNC endpoint") {
		t.Fatalf("want no-endpoint failure, got exit=%d stderr=%q", out.ExitStatus, out.Stderr)
	}
}

func TestRunVerbSkipDeviceFailsWithReason(t *testing.T) {
	out := runVerb(t, &fakeCC{mode: kit.ModeLive, ge: kit.GraphicsEndpoint{Skip: true, SkipMessage: "deployment has no vnc graphics device"}},
		map[string]any{"method": "status"})
	if out.ExitStatus == 0 || !strings.Contains(out.Stderr, "deployment has no vnc graphics device") {
		t.Fatalf("want N/A failure, got exit=%d stderr=%q", out.ExitStatus, out.Stderr)
	}
}

func TestRunVerbBoxModeFails(t *testing.T) {
	out := runVerb(t, &fakeCC{mode: kit.ModeBox}, map[string]any{"method": "status"})
	if out.ExitStatus == 0 || !strings.Contains(out.Stderr, "charly check box") {
		t.Fatalf("want box-mode failure, got exit=%d stderr=%q", out.ExitStatus, out.Stderr)
	}
}

func TestRunVerbScalarShorthandRejected(t *testing.T) {
	// The typed step contract retires the verb-primary scalar shorthand; a raw
	// scalar input must fail naming the map form to migrate to.
	out := NewCheckVerb().RunVerb(context.Background(), &fakeCC{mode: kit.ModeLive}, &spec.Step{Verb: "vnc", Input: "status"})
	if out.ExitStatus == 0 || !strings.Contains(out.Stderr, "scalar shorthand") || !strings.Contains(out.Stderr, "vnc: {method: status}") {
		t.Fatalf("want scalar-shorthand migration failure, got exit=%d stderr=%q", out.ExitStatus, out.Stderr)
	}
}

// rfbServerStub is a minimal RFC 6143 RFB server: version 3.8 handshake with the None
// security type, ServerInit, SetPixelFormat/SetEncodings reads, and Raw-encoded framebuffer
// updates for every FramebufferUpdateRequest.
type rfbServerStub struct {
	ln      net.Listener
	addr    string
	width   uint16
	height  uint16
	img     *image.RGBA
	conns   []net.Conn
	handled chan struct{}
}

func newRfbServerStub(t *testing.T, w, h uint16, img *image.RGBA) *rfbServerStub {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("rfb stub listen: %v", err)
	}
	s := &rfbServerStub{
		ln:      ln,
		addr:    ln.Addr().String(),
		width:   w,
		height:  h,
		img:     img,
		handled: make(chan struct{}),
	}
	go s.acceptLoop()
	return s
}

func (s *rfbServerStub) acceptLoop() {
	first := true
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.conns = append(s.conns, conn)
		go serveRfbConn(conn, s, first)
		first = false
	}
}

func (s *rfbServerStub) Close() {
	_ = s.ln.Close()
	for _, c := range s.conns {
		_ = c.Close()
	}
}

func serveRfbConn(conn net.Conn, s *rfbServerStub, isFirst bool) {
	defer conn.Close() //nolint:errcheck
	if _, err := conn.Write([]byte("RFB 003.008\n")); err != nil {
		return
	}
	var clientVersion [12]byte
	if _, err := io.ReadFull(conn, clientVersion[:]); err != nil {
		return
	}
	if _, err := conn.Write([]byte{1, 1}); err != nil {
		return
	}
	var chosen uint8
	if err := binary.Read(conn, binary.BigEndian, &chosen); err != nil || chosen != 1 {
		return
	}
	if err := binary.Write(conn, binary.BigEndian, uint32(0)); err != nil {
		return
	}
	var ci uint8
	if err := binary.Read(conn, binary.BigEndian, &ci); err != nil {
		return
	}
	_ = ci
	pf := vncPixelFormat{BPP: 32, Depth: 24, TrueColor: 1, RedMax: 255, GreenMax: 255, BlueMax: 255, RedShift: 16, GreenShift: 8, BlueShift: 0}
	name := []byte("opencharly-stub")
	if err := binary.Write(conn, binary.BigEndian, struct {
		Width  uint16
		Height uint16
		PF     vncPixelFormat
		NLen   uint32
	}{s.width, s.height, pf, uint32(len(name))}); err != nil {
		return
	}
	if _, err := conn.Write(name); err != nil {
		return
	}
	msgType, err := readRfbMsg(conn)
	if err != nil {
		return
	}
	if msgType != 0 {
		return
	}
	if err := readRfbBody(conn, 19); err != nil {
		return
	}
	if msgType, err = readRfbMsg(conn); err != nil {
		return
	}
	if msgType != 2 {
		return
	}
	var pad [1]byte
	if _, err := io.ReadFull(conn, pad[:]); err != nil {
		return
	}
	var num uint16
	if err := binary.Read(conn, binary.BigEndian, &num); err != nil {
		return
	}
	if err := readRfbBody(conn, int(num)*4); err != nil {
		return
	}
	if isFirst {
		close(s.handled)
	}
	if err := s.updateLoop(conn); err != nil {
		return
	}
}

func (s *rfbServerStub) updateLoop(conn net.Conn) error {
	for {
		msgType, err := readRfbMsg(conn)
		if err != nil {
			return err
		}
		switch msgType {
		case 3:
			if err := readRfbBody(conn, 9); err != nil {
				return err
			}
			if err := binary.Write(conn, binary.BigEndian, struct {
				MsgType uint8
				Pad     uint8
				NumRect uint16
			}{0, 0, 1}); err != nil {
				return err
			}
			if err := binary.Write(conn, binary.BigEndian, struct {
				X, Y, W, H uint16
				Encoding   int32
			}{0, 0, s.width, s.height, 0}); err != nil {
				return err
			}
			bpp := 4
			data := make([]byte, int(s.width)*int(s.height)*bpp)
			for py := 0; py < int(s.height); py++ {
				for px := 0; px < int(s.width); px++ {
					c := s.img.RGBAAt(px, py)
					off := (py*int(s.width) + px) * bpp
					data[off] = c.B
					data[off+1] = c.G
					data[off+2] = c.R
					data[off+3] = 0
				}
			}
			if _, err := conn.Write(data); err != nil {
				return err
			}
		case 4, 5, 6:
			if err := readRfbBody(conn, 12); err != nil {
				return err
			}
		default:
			return fmt.Errorf("rfb stub: unexpected client message %d", msgType)
		}
	}
}

func readRfbMsg(conn net.Conn) (uint8, error) {
	var b [1]byte
	if _, err := io.ReadFull(conn, b[:]); err != nil {
		return 0, err
	}
	return b[0], nil
}

func readRfbBody(conn net.Conn, n int) error {
	buf := make([]byte, n)
	_, err := io.ReadFull(conn, buf)
	return err
}
