//go:build !panel

package layout

import "os"

// readMAC is the address idme recorded at the factory: /proc/idme on Amazon's kernels, idme's area on
// the eMMC on TECHO5's mainline ones (readIDME).
func readMAC() ([]byte, error) {
	mac, err := readIDME("mac_addr", os.ReadFile)
	if err != nil && (Sparrow() || Ivy()) {
		// No idme on the Lenovo Smart Clock or Smart Display: both are MediaTek units with an MT7668
		// whose own address is a stable factory one (the DHCP server keeps handing a unit the same
		// reserved lease across reboots), so the Wi-Fi chip's address stands in for idme, as it is.
		if b, werr := os.ReadFile("/sys/class/net/wlan0/address"); werr == nil {
			return b, nil
		}
	}
	return mac, err
}
