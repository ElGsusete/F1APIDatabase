package driver

import (
	"strings"
	"unicode"
)

// NormalizeID converts familyName to a lowercase id, stripping accents.
// For collision handling, callers should append a suffix (e.g. debut year).
func NormalizeID(familyName string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(familyName) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(removeAccent(r))
		}
	}
	return b.String()
}

func removeAccent(r rune) rune {
	// Common Latin accents -> ASCII
	switch r {
	case 'á', 'à', 'ä', 'â', 'ã', 'å':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	default:
		return r
	}
}
