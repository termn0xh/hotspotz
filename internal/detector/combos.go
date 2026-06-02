package detector

import (
	"fmt"
	"regexp"
	"strings"
)

// reAPWord matches the word "AP" as a whole word inside a combo group.
// We use \bAP\b to avoid matching e.g. "P2P-AP" if that ever appears — though
// substring "AP" would also be fine for the common case. Word-boundary is the
// false-negative-safe choice: only match when we are confident.
var reAPWord = regexp.MustCompile(`\bAP\b`)

// parseIwListCombos returns true iff at least one valid interface combination
// in the raw `iw list` output allows managed + AP simultaneously.
//
// False-negative-safe: if the section is absent or ambiguous we return false.
// We never silently assume yes.
func parseIwListCombos(raw string) bool {
	lines := strings.Split(raw, "\n")
	found := false

	i := 0
	for i < len(lines) {
		line := lines[i]

		// Look for the section header (may appear under multiple phy blocks).
		if strings.Contains(line, "valid interface combinations:") {
			i++
			// Collect combo specs. Each starts with a line matching `^\s+\*`.
			// Continuation lines (indented, not starting with *) are joined.
			for i < len(lines) {
				l := lines[i]

				// A non-whitespace-leading line that doesn't start with * is a
				// new top-level section — stop collecting for this phy block.
				if len(l) > 0 && l[0] != ' ' && l[0] != '\t' {
					break
				}

				trimmed := strings.TrimLeft(l, " \t")
				if !strings.HasPrefix(trimmed, "*") {
					// Either blank or continuation — skip to next.
					i++
					continue
				}

				// Start of a new combo spec. Gather this line and any
				// continuation lines (indented, not starting with *).
				combo := trimmed[1:] // strip leading *
				i++
				for i < len(lines) {
					cont := lines[i]
					contTrimmed := strings.TrimLeft(cont, " \t")
					if contTrimmed == "" || strings.HasPrefix(contTrimmed, "*") {
						break
					}
					// Non-empty, non-* indented line — continuation of this combo.
					if len(cont) > 0 && (cont[0] == ' ' || cont[0] == '\t') {
						combo += " " + contTrimmed
						i++
					} else {
						break
					}
				}

				if comboHasAPSTA(combo) {
					found = true
					// Keep scanning — no early return so we exhaust parsing
					// correctly, but we can break out of this phy section.
					break
				}
			}
			if found {
				return true
			}
			continue
		}
		i++
	}
	return false
}

// comboHasAPSTA checks a single (possibly joined) combo spec string for both
// a managed group and an AP group.
func comboHasAPSTA(combo string) bool {
	return hasManaged(combo) && hasAP(combo)
}

// hasManaged checks for a #{ ... managed ... } group (case-insensitive).
func hasManaged(combo string) bool {
	return containsInGroup(combo, "managed")
}

// hasAP checks for a #{ ... AP ... } group using whole-word match.
func hasAP(combo string) bool {
	// Extract all #{ ... } groups and check each for \bAP\b.
	start := 0
	for {
		s := strings.Index(combo[start:], "#{")
		if s < 0 {
			break
		}
		s += start
		e := strings.Index(combo[s:], "}")
		if e < 0 {
			break
		}
		group := combo[s : s+e+1]
		if reAPWord.MatchString(group) {
			return true
		}
		start = s + e + 1
	}
	return false
}

// containsInGroup checks whether any #{ ... } group contains the substring.
func containsInGroup(combo, substr string) bool {
	start := 0
	for {
		s := strings.Index(combo[start:], "#{")
		if s < 0 {
			break
		}
		s += start
		e := strings.Index(combo[s:], "}")
		if e < 0 {
			break
		}
		group := strings.ToLower(combo[s : s+e+1])
		if strings.Contains(group, strings.ToLower(substr)) {
			return true
		}
		start = s + e + 1
	}
	return false
}

// SupportsAPSTA runs `iw list` and returns true iff at least one interface
// combination allows managed + AP simultaneously.
func SupportsAPSTA() (bool, error) {
	out, err := runCmd("iw", "list")
	if err != nil {
		return false, fmt.Errorf("iw list failed: %w; cannot determine AP+STA support — install `iw`", err)
	}
	return parseIwListCombos(string(out)), nil
}

// EnsureAPSTA returns a descriptive error if AP+STA mode is not supported.
func EnsureAPSTA() error {
	ok, err := SupportsAPSTA()
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf(
			"AP+STA mode not supported on this WiFi card (no compatible interface combination in `iw list`).\n" +
				"Your card cannot host an access point while staying connected as a client.\n" +
				"Fix: try a USB WiFi adapter that supports AP+STA, or check `iw list` manually for the \"valid interface combinations\" section.",
		)
	}
	return nil
}
