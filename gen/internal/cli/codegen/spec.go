package codegen

import (
	"strings"

	"github.com/bcdxn/opencli/spec"
)

// ArgDefaultApplies reports whether generated code applies the argument's default: only an optional,
// non-variadic, non-passthrough positional argument can have one (the validator rejects the rest).
func ArgDefaultApplies(arg spec.ArgumentItem) bool {
	return arg.Default != nil && !arg.Required && !arg.Variadic && !arg.Passthrough
}

// SpecArgDefault returns the argument's default for the embedded spec that generated help reads, or
// nil if it has none that applies.
func SpecArgDefault(arg spec.ArgumentItem) any {
	if !ArgDefaultApplies(arg) {
		return nil
	}
	return arg.Default
}

// HasDefault reports whether a default value is set. It is a template function because `if` on the
// value itself would treat a default of 0, false or "" as unset.
func HasDefault(v any) bool {
	return v != nil
}

// NewSpecFlagEntry is the spec data of a flag as emitted into the generated help. It carries the raw
// default; each framework's template renders it.
func NewSpecFlagEntry(flag spec.FlagItem) SpecFlagEntry {
	return SpecFlagEntry{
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

// SpecFlagNotes is helpFlagNotes for a flag's spec entry, as a template function for yargs help.
func SpecFlagNotes(e SpecFlagEntry) string {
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

// SpecGlobalFlagEntries returns the global flags that help documents: every declared global flag
// except `help` and `version` (which the frameworks handle themselves) and hidden flags. newEntry
// builds the framework's own entry for each one.
func SpecGlobalFlagEntries(doc *spec.Document, newEntry func(spec.FlagItem) SpecFlagEntry) []SpecFlagEntry {
	if doc.Global == nil {
		return nil
	}
	var entries []SpecFlagEntry
	for _, flag := range doc.Global.Flags {
		if flag.Hidden || flag.Name == "help" || flag.Name == "version" {
			continue
		}
		entries = append(entries, newEntry(flag))
	}
	return entries
}

// ExitCodeValues are the exit codes generated code uses, resolved from the spec's global.exitCodes.
type ExitCodeValues = spec.ResolvedExitCodes

// ResolveExitCodes returns the spec's declared exit codes and the values generated code uses for the
// statuses it can raise. It fails if the spec's exit codes collide.
func ResolveExitCodes(doc *spec.Document) ([]spec.ExitCode, ExitCodeValues, error) {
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
