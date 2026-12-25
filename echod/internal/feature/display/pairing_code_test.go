//go:build !dot

package display

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/feature/notify"
)

// A Bluetooth pairing's code goes up as the device's own card and comes down again, and while it is up the
// screen counts as in use, so it is not left dimmed.
func TestAPairingCodeIsShownAndTakenDown(t *testing.T) {
	t.Cleanup(func() { showPairingCode("") })
	showPairingCode("012345")
	n, up := notify.Get().Showing()
	if !up || n.Message != "012345" || n.Title != tr("cast_pairing_code") || !pairingCodeUp() {
		t.Fatalf("card %+v, up %v, in use %v", n, up, pairingCodeUp())
	}
	showPairingCode("")
	if n, up := notify.Get().Showing(); up || pairingCodeUp() {
		t.Errorf("still up: %+v", n)
	}
}
