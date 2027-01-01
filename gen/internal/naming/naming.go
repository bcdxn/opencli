// Package naming converts the names in an OpenCLI document into identifiers and sorts out flag aliases.
package naming

import (
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ToPascalCase converts a kebab-case, snake_case, or camelCase string to PascalCase.
// "find-by-status" -> "FindByStatus", "photoUrls" -> "PhotoUrls", "petstore" -> "Petstore"
func ToPascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_'
	})
	var result strings.Builder
	for _, p := range parts {
		if len(p) == 0 {
			continue
		}
		runes := []rune(p)
		result.WriteRune(unicode.ToUpper(runes[0]))
		for _, r := range runes[1:] {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// ToCamelCase converts kebab-case or snake_case to camelCase (yargs argv field convention).
// "path-to-req-body" -> "pathToReqBody"
// A name written entirely in capitals is lowercased first: "URL" -> "url", "API-KEY" -> "apiKey"
func ToCamelCase(s string) string {
	if s == "" {
		return s
	}
	if s == strings.ToUpper(s) {
		s = strings.ToLower(s)
	}

	// If the name is already a single token (e.g. "firstName"), preserve internal
	// casing and only lowercase the first rune.
	if !strings.ContainsAny(s, "-_") {
		r := []rune(s)
		r[0] = unicode.ToLower(r[0])
		return string(r)
	}

	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_'
	})
	if len(parts) == 0 {
		return s
	}

	var result strings.Builder
	result.WriteString(strings.ToLower(parts[0]))
	for _, p := range parts[1:] {
		if len(p) == 0 {
			continue
		}
		runes := []rune(p)
		runes[0] = unicode.ToUpper(runes[0])
		result.WriteString(string(runes))
	}
	return result.String()
}

// ToGoPackageName converts a command segment to a valid, lowercase Go package name.
// "find-by-status" -> "findbystatus", "upload-image" -> "uploadimage"
// A result that Go would reject (empty, leading digit, keyword, "init" or "main") is prefixed
// with "pkg": "" -> "pkg", "2fa" -> "pkg2fa", "import" -> "pkgimport"
func ToGoPackageName(s string) string {
	var result strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}

	name := result.String()
	first, _ := utf8.DecodeRuneInString(name)
	// An empty name decodes to utf8.RuneError, which is not a letter.
	if !unicode.IsLetter(first) || token.IsKeyword(name) || name == "init" || name == "main" {
		return "pkg" + name
	}
	return name
}

// BuildMethodName constructs the ActionsInterface method name for a command.
// e.g. ["pet", "find-by-status"] -> "PetFindByStatus"
func BuildMethodName(segments []string) string {
	parts := make([]string, 0, len(segments)+1)
	for _, seg := range segments {
		parts = append(parts, ToPascalCase(seg))
	}
	return strings.Join(parts, "")
}

// IsShortAlias reports whether a flag alias is a short flag (exactly one character, passed as `-x`)
// as opposed to a long flag (two or more characters, passed as `--name`).
func IsShortAlias(alias string) bool {
	return utf8.RuneCountInString(alias) == 1
}

// SplitFlagAliases partitions flag aliases into short (single-character) and long aliases,
// preserving declaration order within each group.
func SplitFlagAliases(aliases []string) (shorts, longs []string) {
	for _, a := range aliases {
		if IsShortAlias(a) {
			shorts = append(shorts, a)
		} else {
			longs = append(longs, a)
		}
	}
	return shorts, longs
}

// SplitAliases returns the first single-char alias as shorthand and all other aliases.
func SplitAliases(aliases []string) (string, []string) {
	shorthand := ""
	extraAliases := make([]string, 0, len(aliases))
	for _, a := range aliases {
		if IsShortAlias(a) && shorthand == "" {
			shorthand = a
			continue
		}
		extraAliases = append(extraAliases, a)
	}
	return shorthand, extraAliases
}
