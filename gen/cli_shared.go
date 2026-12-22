package gen

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bcdxn/opencli/spec"
)

// toPascalCase converts a kebab-case, snake_case, or camelCase string to PascalCase.
// "find-by-status" -> "FindByStatus", "photoUrls" -> "PhotoUrls", "petstore" -> "Petstore"
func toPascalCase(s string) string {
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

// toCamelCase converts kebab-case or snake_case to camelCase (yargs argv field convention).
// "path-to-req-body" -> "pathToReqBody"
func toCamelCase(s string) string {
	if s == "" {
		return s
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

// toGoPackageName converts a command segment to a valid, lowercase Go package name.
// "find-by-status" -> "findbystatus", "upload-image" -> "uploadimage"
func toGoPackageName(s string) string {
	var result strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// toGoType maps an OpenCLI spec type string to a Go type.
func toGoType(t string, variadic bool) string {
	base := map[string]string{
		"string":  "string",
		"integer": "int64",
		"boolean": "bool",
		"number":  "float64",
		// count flags are bound by the framework's own counting support, which uses a plain int
		"count": "int",
	}[t]
	if base == "" {
		base = "string"
	}
	if variadic {
		return "[]" + base
	}
	return base
}

// goArgGoType is the Go type of a positional argument as the action receives it. Positional values
// arrive from the framework as strings. A variadic argument collects every remaining positional value
// and a passthrough argument collects everything after the `--` terminator, so both are string slices.
func goArgGoType(arg spec.ArgumentItem) string {
	if arg.Variadic || arg.Passthrough {
		return "[]string"
	}
	return "string"
}

// goArgFieldType is goArgGoType, but using the generated enum type (and a slice of it for variadic
// arguments) when the argument declares choices. Passthrough values are never constrained by choices.
func goArgFieldType(arg spec.ArgumentItem, typeName string) string {
	if typeName == "" || arg.Passthrough {
		return goArgGoType(arg)
	}
	if arg.Variadic {
		return "[]" + typeName
	}
	return typeName
}

// positionalArgIndexes returns, for each argument, its index among the positional arguments (those
// that are not passthrough), or -1 for passthrough arguments, which are not positional.
func positionalArgIndexes(args []spec.ArgumentItem) []int {
	out := make([]int, len(args))
	next := 0
	for i, arg := range args {
		if arg.Passthrough {
			out[i] = -1
			continue
		}
		out[i] = next
		next++
	}
	return out
}

// toTSType maps an OpenCLI spec type to a TypeScript type string.
func toTSType(t string, variadic bool) string {
	base := map[string]string{
		"string":  "string",
		"integer": "number",
		"boolean": "boolean",
		"number":  "number",
		"count":   "number",
	}[t]
	if base == "" {
		base = "string"
	}
	if variadic {
		return base + "[]"
	}
	return base
}

// buildMethodName constructs the ActionsInterface method name for a command.
// e.g. binaryPascal="Petstore", segments=["pet","add"] -> "PetstorePetAdd"
func buildMethodName(segments []string) string {
	parts := make([]string, 0, len(segments)+1)
	for _, seg := range segments {
		parts = append(parts, toPascalCase(seg))
	}
	return strings.Join(parts, "")
}

// isShortAlias reports whether a flag alias is a short flag (exactly one character, passed as `-x`)
// as opposed to a long flag (two or more characters, passed as `--name`).
func isShortAlias(alias string) bool {
	return utf8.RuneCountInString(alias) == 1
}

// splitFlagAliases partitions flag aliases into short (single-character) and long aliases,
// preserving declaration order within each group.
func splitFlagAliases(aliases []string) (shorts, longs []string) {
	for _, a := range aliases {
		if isShortAlias(a) {
			shorts = append(shorts, a)
		} else {
			longs = append(longs, a)
		}
	}
	return shorts, longs
}

// splitAliases returns the first single-char alias as shorthand and all other aliases.
func splitAliases(aliases []string) (string, []string) {
	shorthand := ""
	extraAliases := make([]string, 0, len(aliases))
	for _, a := range aliases {
		if isShortAlias(a) && shorthand == "" {
			shorthand = a
			continue
		}
		extraAliases = append(extraAliases, a)
	}
	return shorthand, extraAliases
}

// goAltKind returns, as a quoted Go string literal, the schema type of a flag's base Go type
// (string, integer, number or boolean), looking through a slice for variadic flags.
func goAltKind(goType string) string {
	switch strings.TrimPrefix(goType, "[]") {
	case "int64":
		return `"integer"`
	case "float64":
		return `"number"`
	case "bool":
		return `"boolean"`
	}
	return `"string"`
}

// requiredFlagMessage is the user-facing error for a required flag that was not provided. When the
// flag has alternative sources it names them, e.g. `--token is required (or set $REPRO_TOKEN)`.
func requiredFlagMessage(flagName string, sources []spec.AlternativeSource) string {
	msg := "--" + flagName + " is required"
	var hints []string
	for _, src := range sources {
		switch src.Type {
		case "$ENV":
			hints = append(hints, "$"+src.Property)
		case "$FILE":
			hints = append(hints, "config property "+src.Property)
		}
	}
	if len(hints) == 0 {
		return msg
	}
	return msg + " (or set " + strings.Join(hints, " or ") + ")"
}
