//go:build linux

package btaudio

import (
	"slices"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/lib/bluez"
)

func shownCodes(f *Feature) *[]string {
	var got []string
	f.Code.Listen(func(code string) { got = append(got, code) })
	return &got
}

// The code comes down once its device is paired, or has gone, and not for what says neither.
func TestThePairingCodeComesDownWhenThePairingEnds(t *testing.T) {
	const phone = "/dev_phone"
	type look = map[string]bluez.Device
	on := bluez.Device{Connected: true}
	paired := bluez.Device{Connected: true, Paired: true}
	for name, c := range map[string]struct {
		again bool
		looks []look
		down  bool
	}{
		"paired":                {false, []look{{phone: on}, {phone: paired}}, true},
		"refused on the phone":  {false, []look{{phone: on}, {phone: {}}}, true},
		"dropped by bluetoothd": {false, []look{{phone: on}, {}}, true},
		"still asking":          {false, []look{{phone: on}, {phone: on}}, false},
		"not connected yet":     {false, []look{{}, {phone: {}}}, false},
		"another phone paired":  {false, []look{{phone: on, "/dev_other": paired}}, false},
		"paired before":         {true, []look{{phone: paired}}, false},
		"paired before, left":   {true, []look{{phone: paired}, {phone: {Paired: true}}}, true},
	} {
		f := &Feature{}
		got := shownCodes(f)
		f.codeUp(phone, "012345", c.again)
		for _, l := range c.looks {
			f.followCode(l)
		}
		want := []string{"012345"}
		if c.down {
			want = append(want, "")
		}
		f.followCode(look{})
		if !slices.Equal((*got)[:min(len(*got), len(want))], want) || c.down && len(*got) != 2 {
			t.Errorf("%s: shown %q, want %q", name, *got, want)
		}
	}
}

// The window closing, by itself or by hand, takes the code down; opening one leaves the screen alone.
func TestThePairingCodeComesDownWithTheWindow(t *testing.T) {
	for name, set := range map[string]func(*Feature, bool){
		"phone pairing": (*Feature).SetPhonePairing,
		"pairing mode":  (*Feature).SetPairing,
	} {
		f, _, timers, _ := pairingHarness(t)
		got := shownCodes(f)
		set(f, true)
		f.pairingCode("/dev_phone", "012345")
		set(f, false)
		if want := []string{"012345", ""}; !slices.Equal(*got, want) {
			t.Errorf("%s off: shown %q, want %q", name, *got, want)
		}
		set(f, true)
		f.pairingCode("/dev_phone", "543210")
		(*timers)[len(*timers)-1]()
		if want := []string{"012345", "", "543210", ""}; !slices.Equal(*got, want) {
			t.Errorf("%s run out: shown %q, want %q", name, *got, want)
		}
	}
}
