package detector

// HWMode returns the 802.11 hardware mode for a given channel.
// Returns "a" for channels > 14, "g" for channels 1-14, "" for invalid.
func HWMode(channel int) string {
	switch {
	case channel > 14:
		return "a"
	case channel >= 1:
		return "g"
	default:
		return ""
	}
}
