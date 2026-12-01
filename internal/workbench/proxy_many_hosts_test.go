package workbench

import (
	"fmt"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
)

// The route dialog's comboboxes name every choice on every paint. Naming each
// through a scan of the catalog made a frame quadratic in the number of hosts:
// 8000 hosts took over half a second a frame (issue #1985). The names now come
// from the walk that builds the choices, and must still follow a rename.
func TestTheRouteDialogStaysQuickWithManyHosts(t *testing.T) {
	state := newTestState(t, testOptions(t))
	template := state.hosts[0]
	state.hosts = state.hosts[:0]
	for i := 0; i < 8000; i++ {
		host := template
		host.ID = uint32(i + 1)
		host.Label = fmt.Sprintf("host-%05d", i)
		host.Address = fmt.Sprintf("10.0.%d.%d", i/250, i%250)
		state.hosts = append(state.hosts, host)
	}
	state.nextHostID = 8001
	state.hostDataChanged()
	state.openProxyDialog()
	var canvas gfx.Canvas
	start := time.Now()
	for i := 0; i < 5; i++ {
		state.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
	}
	// Generous enough for a slow CI machine; the quadratic naming took
	// seconds here.
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("five frames of the route dialog over 8000 hosts took %v", elapsed)
	}

	state.proxyJumpChoices()
	if got := state.hostPickerName(42); got != "host-00041" {
		t.Fatalf("host 42 is named %q", got)
	}
	state.hosts[41].Label = "renamed"
	state.proxyJumpChoices()
	if got := state.hostPickerName(42); got != "renamed" {
		t.Fatalf("a renamed host is still named %q", got)
	}
}
