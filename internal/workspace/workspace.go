// Package workspace provides Opala Consultoria repository root discovery
// and shared naming/string utilities.
package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var kebabRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var nonAlnumRe = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// FindRoot locates the opala-consultoria repository root by checking an
// explicit override first, then walking up from the current working directory.
func FindRoot(explicit string) (string, error) {
	if explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		if isOpalaRoot(abs) {
			return abs, nil
		}
		return "", errors.New("explicit --root does not contain projects/_template: " + abs)
	}

	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if isOpalaRoot(dir) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", errors.New("could not locate opala-consultoria root (missing projects/_template)")
}

func isOpalaRoot(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "projects", "_template"))
	return err == nil && info.IsDir()
}

// IsKebabCase reports whether s is a valid lowercase kebab-case identifier.
func IsKebabCase(s string) bool {
	return kebabRe.MatchString(s)
}

// ToPascalCase converts a kebab-case string (e.g., "booking-history") to PascalCase.
func ToPascalCase(kebab string) string {
	parts := strings.Split(kebab, "-")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		runes := []rune(strings.ToLower(p))
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

// Slugify normalizes an arbitrary title into an ASCII kebab-case slug.
func Slugify(title string) string {
	folded := accentReplacer.Replace(strings.ToLower(title))
	var ascii strings.Builder
	for _, r := range folded {
		if r <= 127 {
			ascii.WriteRune(r)
		}
	}
	slug := nonAlnumRe.ReplaceAllString(ascii.String(), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "decision"
	}
	return slug
}
