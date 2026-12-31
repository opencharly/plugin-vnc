package vnc

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAVncMethodAndItsModifiers(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#VncCheck": {
		`{"method":"status"}`: true,
		`{"method":"screenshot","artifact":"/tmp/a.png","artifact_min_bytes":1}`: true,
		`{"method":"click","x":10,"y":20,"button":"left"}`:                       true,
		`{"method":"mouse","x":10,"y":20}`:                                       true,
		`{"method":"type","text":"hello"}`:                                       true,
		`{"method":"key","key":"Return"}`:                                        true,
		`{"method":"rfb","http_method":"fbupdate-request","params":"{}"}`:        true,
		`{"method":"status","artifact_min_dimensions":"bad"}`:                    false,
		`{"method":"click","x":1.5}`:                                             false,
		`{"method":"open"}`:                                                      false,
		`{}`:                                                                     false,
		`{"method":"status","unknown":true}`:                                     false,
		`"status"`:                                                               false,
	}})
}
