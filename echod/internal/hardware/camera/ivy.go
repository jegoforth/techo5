//go:build !dot && !spot && !panel

package camera

import "github.com/HuskerMinion/techo5/echod/internal/layout"

// The Lenovo Smart Display 7 has MediaTek's camera nodes, as the Shows do, but another sensor, and
// nothing here has been set up for it. Until its microphone switch was read, the mute could not be, and
// that alone refused every request for a picture; now it is refused by name.
func init() {
	if layout.Ivy() {
		notSetUp = true
	}
}
