package gen

import (
	"fmt"
	"strconv"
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

// goArgIsTyped reports whether a positional argument is delivered as a typed value (int64, float64
// or bool) that generated code parses from the command line. String arguments and passthrough
// arguments (which are always strings) are not.
func goArgIsTyped(arg spec.ArgumentItem) bool {
	return !arg.Passthrough && (arg.Type == "integer" || arg.Type == "number" || arg.Type == "boolean")
}

// goArgIsEnum reports whether a positional argument is typed as a generated enum: it has choices and
// is a string, like a flag with choices. The values of an integer, number or boolean argument stay
// typed values, checked against their choices when parsed.
func goArgIsEnum(arg spec.ArgumentItem) bool {
	return len(arg.Choices) > 0 && !arg.Passthrough && (arg.Type == "string" || arg.Type == "")
}

// goArgGoType is the Go type of a positional argument as the action receives it: its declared type
// (string, int64, float64 or bool), or a slice of it for a variadic argument. A passthrough argument
// collects everything after the `--` terminator, so it is always a string slice.
func goArgGoType(arg spec.ArgumentItem) string {
	if arg.Passthrough {
		return "[]string"
	}
	return toGoType(arg.Type, arg.Variadic)
}

// goArgFieldType is goArgGoType, but using the generated enum type (and a slice of it for variadic
// arguments) when the argument is an enum.
func goArgFieldType(arg spec.ArgumentItem, typeName string) string {
	if typeName == "" || arg.Passthrough {
		return goArgGoType(arg)
	}
	if arg.Variadic {
		return "[]" + typeName
	}
	return typeName
}

// goArgParse describes how generated code reads a typed positional argument from its text: the
// generated parse function (see args.tmpl), and the hint appended to the error for a bad value. Both
// are empty for an argument that is not typed.
func goArgParse(arg spec.ArgumentItem) (fn, expected string) {
	if !goArgIsTyped(arg) {
		return "", ""
	}
	switch arg.Type {
	case "integer":
		return "parseIntegerArg", " (expected an integer)"
	case "number":
		return "parseNumberArg", " (expected a number)"
	default:
		return "parseBooleanArg", " (expected true or false)"
	}
}

// goArgChoiceLits returns the Go literals of the choices of a typed (integer, number or boolean)
// argument, which generated code checks the parsed value against. It is nil for any other argument.
func goArgChoiceLits(arg spec.ArgumentItem) []string {
	if !goArgIsTyped(arg) {
		return nil
	}
	var lits []string
	for _, c := range arg.Choices {
		lits = append(lits, spec.ScalarString(c.Value))
	}
	return lits
}

// goFlagChoiceLits returns the Go literals of the choices of an integer, number or boolean flag,
// which generated code checks the resolved value against. It is nil for a flag without choices and for
// a string flag, whose choices become a generated enum.
func goFlagChoiceLits(flag spec.FlagItem) []string {
	if flag.Type == "string" || flag.Type == "" || flag.IsCount() {
		return nil
	}
	var lits []string
	for _, c := range flag.Choices {
		lits = append(lits, spec.ScalarString(c.Value))
	}
	return lits
}

// anyChoiceLits reports whether any of the flag entries has choices that generated code checks as
// numbers or booleans. The lits function returns an entry's literals.
func anyChoiceLits[E any](entries []E, lits func(E) []string) bool {
	for _, e := range entries {
		if len(lits(e)) > 0 {
			return true
		}
	}
	return false
}

// argDefaultApplies reports whether generated code applies the argument's default: only an optional,
// non-variadic, non-passthrough positional argument can have one (the validator rejects the rest).
func argDefaultApplies(arg spec.ArgumentItem) bool {
	return arg.Default != nil && !arg.Required && !arg.Variadic && !arg.Passthrough
}

// goArgDefaultLit returns the Go literal for an argument's default, or "" if it has none. It has the
// argument's own type: a quoted string, or a plain decimal number or boolean (see spec.ScalarString)
// that Go assigns to an int64, float64 or bool field. A generated enum wraps it in its own type.
func goArgDefaultLit(arg spec.ArgumentItem) string {
	if !argDefaultApplies(arg) {
		return ""
	}
	if goArgIsTyped(arg) {
		return spec.ScalarString(arg.Default)
	}
	return strconv.Quote(spec.ScalarString(arg.Default))
}

// specArgDefault returns the argument's default for the embedded spec that generated help reads, or
// nil if it has none that applies.
func specArgDefault(arg spec.ArgumentItem) any {
	if !argDefaultApplies(arg) {
		return nil
	}
	return arg.Default
}

// hasDefault reports whether a default value is set. It is a template function because `if` on the
// value itself would treat a default of 0, false or "" as unset.
func hasDefault(v any) bool {
	return v != nil
}

// goDefaultLiteral renders a default value as the Go literal generated code embeds in a
// spec.ArgumentItem (whose Default field is an `any`), e.g. `"./pet.json"`, `3` or `true`. Numbers
// use plain decimal notation (see spec.ScalarString), never an exponent such as 1e+06.
func goDefaultLiteral(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	return spec.ScalarString(v)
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

// requiredFlagHint names the alternative sources of a required flag, for the "or set ..." hint in the
// error shown when it is missing, e.g. `or set $REPRO_TOKEN or config property $.auth.token`. It is
// empty for a flag without alternative sources.
func requiredFlagHint(sources []spec.AlternativeSource) string {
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
		return ""
	}
	return "or set " + strings.Join(hints, " or ")
}

// formatSpecAltSources formats alternative sources as a Go composite literal of the spec package's
// type, for the spec.FlagItem values that generated help renders.
func formatSpecAltSources(sources []spec.AlternativeSource) string {
	parts := make([]string, len(sources))
	for i, s := range sources {
		parts[i] = fmt.Sprintf("{Type: %q, Property: %q}", s.Type, s.Property)
	}
	return "[]spec.AlternativeSource{" + strings.Join(parts, ", ") + "}"
}

// newSpecFlagEntry is the spec data of a flag as emitted into the generated help. It carries the raw
// default; each framework's template renders it.
func newSpecFlagEntry(flag spec.FlagItem) specFlagEntry {
	return specFlagEntry{
		Name:       flag.Name,
		Summary:    flag.Summary,
		Aliases:    flag.Aliases,
		Type:       flag.Type,
		Variadic:   flag.Variadic,
		Default:    flag.Default,
		Required:   flag.Required,
		AltSources: flag.AltSources,
	}
}

// specFlagNotes is helpFlagNotes for a flag's spec entry, as a template function for yargs help.
func specFlagNotes(e specFlagEntry) string {
	return helpFlagNotes(spec.FlagItem{Required: e.Required, Default: e.Default, AltSources: e.AltSources})
}

// helpFlagNotes is the text help appends to a flag: whether it must be given and where else its
// value can come from, e.g.: `(required) [env: REPRO_TOKEN, file: $.auth.token]`. A flag with a
// default is never reported as required, since the default satisfies it. Generated Go help builds
// the same text at runtime (flagNotesText); yargs help receives it precomputed.
func helpFlagNotes(flag spec.FlagItem) string {
	var notes []string
	if flag.Required && flag.Default == nil {
		notes = append(notes, "(required)")
	}
	if sources := helpAltSourceNames(flag.AltSources); len(sources) > 0 {
		notes = append(notes, "["+strings.Join(sources, ", ")+"]")
	}
	return strings.Join(notes, " ")
}

// helpAltSourceNames names each alternative source as help shows it, e.g.: `env: REPRO_TOKEN` or
// `file: $.auth.token`.
func helpAltSourceNames(sources []spec.AlternativeSource) []string {
	names := make([]string, 0, len(sources))
	for _, src := range sources {
		kind := "file"
		if src.Type == "$ENV" {
			kind = "env"
		}
		names = append(names, kind+": "+src.Property)
	}
	return names
}

// specGlobalFlagEntries returns the global flags that help documents: every declared global flag
// except `help` and `version` (which the frameworks handle themselves) and hidden flags. newEntry
// builds the framework's own entry for each one.
func specGlobalFlagEntries(doc *spec.Document, newEntry func(spec.FlagItem) specFlagEntry) []specFlagEntry {
	if doc.Global == nil {
		return nil
	}
	var entries []specFlagEntry
	for _, flag := range doc.Global.Flags {
		if flag.Hidden || flag.Name == "help" || flag.Name == "version" {
			continue
		}
		entries = append(entries, newEntry(flag))
	}
	return entries
}

// exitCodeValues are the exit codes generated code uses, resolved from the spec's global.exitCodes.
type exitCodeValues = spec.ResolvedExitCodes

// resolveExitCodes returns the spec's declared exit codes and the values generated code uses for the
// statuses it can raise. It fails if the spec's exit codes collide.
func resolveExitCodes(doc *spec.Document) ([]spec.ExitCode, exitCodeValues, error) {
	var codes []spec.ExitCode
	if doc.Global != nil {
		codes = doc.Global.ExitCodes
	}
	vals, err := spec.ResolveExitCodes(codes)
	if err != nil {
		return nil, vals, err
	}
	return codes, vals, nil
}

// goChoiceEntries returns the enum constants of a choice list for the Go frameworks (cobra and
// urfave/cli): one per choice, named after typeName plus the choice's canonical text.
func goChoiceEntries(choices []spec.Choice, typeName string) []cliChoiceEntry {
	var entries []cliChoiceEntry
	for _, c := range choices {
		valStr := spec.ScalarString(c.Value)
		entries = append(entries, cliChoiceEntry{
			ConstName: typeName + toPascalCase(valStr),
			Value:     valStr,
		})
	}
	return entries
}
