//go:build linux

package btaudio

import "github.com/HuskerMinion/techo5/echod/internal/lib/bluez"

// pairCode is the pairing whose code is on the screen. bluetoothd does not tell the agent how a pairing
// it has answered went, so that is read from the device: paired, or gone.
type pairCode struct {
	path  string
	again bool // paired already when it asked, so being paired says nothing
	seen  bool // seen connected since: the code can arrive before the connection does
}

// over is whether the pairing has ended, from its device as it is now; known is false when bluetoothd
// has dropped it.
func (c *pairCode) over(d bluez.Device, known bool) bool {
	if known && d.Connected {
		c.seen = true
	}
	return known && d.Paired && !c.again || c.seen && (!known || !d.Connected)
}

// codeUp shows the code of the pairing with the device at path.
func (f *Feature) codeUp(path, code string, again bool) {
	f.codeShow.Lock()
	defer f.codeShow.Unlock()
	f.mu.Lock()
	f.code = &pairCode{path: path, again: again}
	f.mu.Unlock()
	f.Code.Emit(code)
}

// codeDown takes the code down, if one is up.
func (f *Feature) codeDown() {
	f.codeShow.Lock()
	defer f.codeShow.Unlock()
	f.mu.Lock()
	up := f.code != nil
	f.code = nil
	f.mu.Unlock()
	if up {
		f.Code.Emit("")
	}
}

// followCode takes the code down once its pairing is over, from the devices of one look.
func (f *Feature) followCode(byPath map[string]bluez.Device) {
	f.mu.Lock()
	over := false
	if f.code != nil {
		d, known := byPath[f.code.path]
		over = f.code.over(d, known)
	}
	f.mu.Unlock()
	if over {
		f.codeDown()
	}
}
