package engine

import "strings"

// releaseVersion extracts one unambiguous, explicit numeric version from
// bounded release wording. Bare numbers (dates, counts, prices) are not
// versions. Trailing zero components are equivalent: 4.0 and version 4.
// This is a comparison hint, not a change to stored identifiers or terms.
func releaseVersion(text string) string {
	words := strings.Fields(strings.ToLower(boundedClusterText(text)))
	hasRelease := false
	for _, raw := range words {
		switch strings.Trim(raw, ".,:;!?()[]{}\"'“”") {
		case "release", "released", "releases", "launch", "launched", "launches", "update", "updated", "updates", "ships", "shipped":
			hasRelease = true
		}
	}
	if !hasRelease {
		return ""
	}
	found := ""
	for i, raw := range words {
		value := strings.Trim(raw, ".,:;!?()[]{}\"'“”")
		explicit := i > 0 && strings.Trim(words[i-1], ".,:;!?()[]{}\"'“”") == "version"
		if strings.HasPrefix(value, "v") {
			value = strings.TrimPrefix(value, "v")
			explicit = true
		}
		if !explicit && !strings.Contains(value, ".") {
			continue
		}
		parts := strings.Split(value, ".")
		if len(parts) > 3 {
			continue
		}
		valid := true
		for _, part := range parts {
			if len(part) == 0 || len(part) > 6 || (len(part) > 1 && part[0] == '0') {
				valid = false
				break
			}
			for _, r := range part {
				if r < '0' || r > '9' {
					valid = false
					break
				}
			}
		}
		if !valid {
			continue
		}
		for len(parts) > 1 && parts[len(parts)-1] == "0" {
			parts = parts[:len(parts)-1]
		}
		key := strings.Join(parts, ".")
		if found != "" && found != key {
			return ""
		}
		found = key
	}
	return found
}
