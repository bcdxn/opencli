// Package cobra generates a CLI for the github.com/spf13/cobra framework.
package cobra

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/bcdxn/opencli/gen/internal/cli/codegen"
	"github.com/bcdxn/opencli/gen/internal/cli/gocommon"
	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// cliAllCommandsTmplData is the template data passed to gencli/* templates.
type cliAllCommandsTmplData struct {
	gocommon.ProgramData
	GlobalFlags []cobraFlagEntry
	// HasShortAliases is true if any flag has more than one single-character alias, in which case
	// run.gen.go includes the helper that binds the additional shorthands.
	HasShortAliases bool
}

// cobraCommandFileTmplData is the template data passed to command.tmpl.
// All generated files belong to package gencli, so no cross-package imports are needed.
type cobraCommandFileTmplData struct {
	gocommon.CommandData
	GoFlags     []cobraFlagEntry
	GlobalFlags []cobraFlagEntry // non-help/version global flags, shared by all leaf commands
}

// cobraFlagEntry describes how to bind a flag in a cobra command.
type cobraFlagEntry struct {
	gocommon.FlagEntry
	VarName      string
	CobraBindFn  string
	Shorthand    string   // first single-char alias, or empty string (pflag supports exactly one)
	ExtraShorts  []string // additional single-char aliases; bound as hidden flags sharing the flag's value
	ExtraAliases []string // long (multi-char) aliases; mapped via SetNormalizeFunc
}

// newCobraFlagEntry builds the binding of a flag; typeName is its generated enum type, if any.
func newCobraFlagEntry(flag spec.FlagItem, typeName string) cobraFlagEntry {
	shorthand, extraShorts, extraAliases := cobraSplitAliases(flag.Aliases)
	entry := cobraFlagEntry{
		FlagEntry:    gocommon.NewFlagEntry(flag, typeName),
		VarName:      "flag" + naming.ToPascalCase(flag.Name),
		CobraBindFn:  cobraBindFn(flag.Type, flag.Variadic),
		Shorthand:    shorthand,
		ExtraShorts:  extraShorts,
		ExtraAliases: extraAliases,
	}
	entry.Default = cobraDefaultVal(flag.Default, flag.Type, flag.Variadic)
	return entry
}

//go:embed templates
var cobraTemplateFiles embed.FS

func Generate(doc *spec.Document, opts *codegen.Options) (map[string][]byte, error) {
	program, err := codegen.NewProgramData(doc, opts)
	if err != nil {
		return nil, err
	}

	out := make(map[string][]byte)

	var leafCommands []gocommon.CmdEntry
	var cmdFiles []cobraCommandFileTmplData

	rootCmd := doc.Commands
	walkCmdTree(rootCmd, []string{}, program, &leafCommands, &cmdFiles)

	if rootCmd.Summary == "" {
		cmdFiles[0].Summary = doc.Info.Summary
	}
	if rootCmd.Description == "" {
		cmdFiles[0].Description = doc.Info.Description
	}

	var globalFlags []cobraFlagEntry
	if doc.Global != nil {
		for _, flag := range doc.Global.Flags {
			if flag.Name == "help" || flag.Name == "version" {
				continue
			}

			// Choice-constrained globals get the same enum metadata as command flags so
			// that generated handlers validate both CLI values and alternative-sourced
			// resolved values with IsValid(). The GoType stays the base type (not the
			// enum name): it is used for pflag binding in run.tmpl and for resolver
			// lookup in resolveFlagValue, which keys on the base type ("string", "[]string",
			// "int64", ...). A variadic flag's struct field is a slice of the enum and its values
			// are converted with parse<Type>Slice, exactly as for command flags.
			typeName, choices := gocommon.GoFlagEnum(flag, program.BinaryPascal)
			entry := newCobraFlagEntry(flag, typeName)
			entry.Choices = choices
			globalFlags = append(globalFlags, entry)
		}
	}

	allCmdsData := cliAllCommandsTmplData{
		ProgramData:     gocommon.ProgramData{ProgramData: program, LeafCommands: leafCommands},
		GlobalFlags:     globalFlags,
		HasShortAliases: hasExtraShorts(globalFlags),
	}
	// Which support files and helpers are needed depends on all the arguments and flags.
	for _, flag := range globalFlags {
		allCmdsData.AddFlag(flag.FlagEntry)
	}
	for _, cmdFile := range cmdFiles {
		allCmdsData.AddArgs(cmdFile.GoArgs)
		for _, flag := range cmdFile.GoFlags {
			allCmdsData.AddFlag(flag.FlagEntry)
		}
		allCmdsData.HasShortAliases = allCmdsData.HasShortAliases || hasExtraShorts(cmdFile.GoFlags)
	}

	funcMap := cobraTemplateFuncMap()

	type gencliFile struct {
		outPath  string
		tmplPath string
	}
	gencliFiles := []gencliFile{
		{"gencli/actions.gen.go", "templates/gencli/actions.tmpl"},
		// Only emitted when at least one flag declares alternative sources, so that
		// specs without this feature produce no extra files or imports.
	}
	if allCmdsData.HasAltSources {
		gencliFiles = append(gencliFiles, gencliFile{"gencli/config.gen.go", "templates/gencli/config.tmpl"})
	}
	// Only emitted when a positional argument is an integer, number or boolean, or such a flag has choices.
	if allCmdsData.HasValueHelpers {
		gencliFiles = append(gencliFiles, gencliFile{"gencli/values.gen.go", "templates/gencli/values.tmpl"})
	}
	gencliFiles = append(gencliFiles, []gencliFile{
		{"gencli/errors.gen.go", "templates/gencli/errors.tmpl"},
		{"gencli/help.gen.go", "templates/gencli/help.tmpl"},
		{"gencli/iostreams.gen.go", "templates/gencli/iostreams.tmpl"},
		{"gencli/params.gen.go", "templates/gencli/params.tmpl"},
	}...)

	for _, f := range gencliFiles {
		content, err := renderCobraTemplate(f.tmplPath, funcMap, allCmdsData)
		if err != nil {
			return nil, fmt.Errorf("rendering %s: %w", f.outPath, err)
		}
		formatted, err := format.Source(content)
		if err != nil {
			return nil, fmt.Errorf("formatting %s: %w\nsource:\n%s", f.outPath, err, content)
		}
		out[f.outPath] = formatted
	}

	runContent, err := renderCobraTemplate("templates/gencli/run.tmpl", funcMap, allCmdsData)
	if err != nil {
		return nil, fmt.Errorf("rendering gencli/run.gen.go: %w", err)
	}
	formattedRun, err := format.Source(runContent)
	if err != nil {
		return nil, fmt.Errorf("formatting gencli/run.gen.go: %w\nsource:\n%s", err, runContent)
	}
	out["gencli/run.gen.go"] = formattedRun

	for _, cmdFile := range cmdFiles {
		cmdFile.GlobalFlags = globalFlags
		content, err := renderCobraTemplate("templates/gencli/command.tmpl", funcMap, cmdFile)
		if err != nil {
			return nil, fmt.Errorf("rendering %s: %w", cmdFile.OutPath, err)
		}
		formatted, err := format.Source(content)
		if err != nil {
			return nil, fmt.Errorf("formatting %s: %w\nsource:\n%s", cmdFile.OutPath, err, content)
		}
		out[cmdFile.OutPath] = formatted
	}

	return out, nil
}

// walkCmdTree recursively collects template data for all commands in the tree.
func walkCmdTree(
	cmd *spec.CommandItem,
	parentSegments []string,
	program codegen.ProgramData,
	leafCommands *[]gocommon.CmdEntry,
	cmdFiles *[]cobraCommandFileTmplData,
) {
	segments := codegen.AppendSegment(parentSegments, cmd.Segment)
	cmdFile := cobraCommandFileTmplData{CommandData: gocommon.NewCommandData(cmd, segments, program)}

	if !cmdFile.IsGroup {
		*leafCommands = append(*leafCommands, gocommon.NewCmdEntry(cmd, cmdFile.MethodName))
	}
	for _, flag := range cmd.Flags {
		typeName, _ := gocommon.GoFlagEnum(flag, cmdFile.MethodName)
		cmdFile.GoFlags = append(cmdFile.GoFlags, newCobraFlagEntry(flag, typeName))
	}
	*cmdFiles = append(*cmdFiles, cmdFile)

	for _, subcmd := range cmd.Commands {
		walkCmdTree(subcmd, segments, program, leafCommands, cmdFiles)
	}
}

func renderCobraTemplate(tmplPath string, funcMap template.FuncMap, data any) ([]byte, error) {
	content, err := cobraTemplateFiles.ReadFile(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("reading template %s: %w", tmplPath, err)
	}

	t, err := template.New(filepath.Base(tmplPath)).Funcs(funcMap).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("parsing template %s: %w", tmplPath, err)
	}
	if t, err = gocommon.ParseGoCommonTemplates(t); err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("executing template %s: %w", tmplPath, err)
	}

	return buf.Bytes(), nil
}

// cobraSplitAliases partitions a flag's aliases for cobra/pflag, which supports exactly one
// single-character shorthand per flag. The first short alias becomes the shorthand; any further short
// aliases are returned separately (bound as hidden flags sharing the flag's value); long aliases are
// mapped onto the flag with a normalize function.
func cobraSplitAliases(aliases []string) (shorthand string, extraShorts, longs []string) {
	shorts, longs := naming.SplitFlagAliases(aliases)
	if len(shorts) > 0 {
		shorthand = shorts[0]
		extraShorts = shorts[1:]
	}
	return shorthand, extraShorts, longs
}

func hasExtraShorts(flags []cobraFlagEntry) bool {
	for _, f := range flags {
		if len(f.ExtraShorts) > 0 {
			return true
		}
	}
	return false
}

func cobraTemplateFuncMap() template.FuncMap {
	return template.FuncMap{
		"goString": func(s string) string {
			return fmt.Sprintf("%q", s)
		},
		"hasDefault":       codegen.HasDefault,
		"goDefaultLiteral": gocommon.GoDefaultLiteral,
		"specFlagDefault":  func(e codegen.SpecFlagEntry) string { return cobraDefaultVal(e.Default, e.Type, e.Variadic) },
		"flagChecks":       gocommon.GoFlagChecks,
		// flagGiven is how cobra asks whether a flag was given on the command line
		"flagGiven":      func(name string) string { return fmt.Sprintf("c.Flags().Changed(%q)", name) },
		"hasExtraShorts": hasExtraShorts,
		"hasExtraAliases": func(flags []cobraFlagEntry) bool {
			for _, f := range flags {
				if len(f.ExtraAliases) > 0 {
					return true
				}
			}
			return false
		},
		"altSources":       gocommon.FormatAltSources,
		"specAltSources":   gocommon.FormatSpecAltSources,
		"requiredFlagHint": gocommon.RequiredFlagHint,
		"anyMustBeGiven":   gocommon.AnyMustBeGiven[cobraFlagEntry],
		"anyFlagBounds": func(a, b []cobraFlagEntry) bool {
			return gocommon.AnyBounds(a, cobraBounds) || gocommon.AnyBounds(b, cobraBounds)
		},
		"altKind":     gocommon.GoAltKind,
		"isSliceType": func(goType string) bool { return strings.HasPrefix(goType, "[]") },
		// resolveFlagValue returns the Go expression that yields a flag's value inside
		// RunE. Without alternative sources it is just the bound variable (optionally cast
		// to a generated choices type). With alternative sources it calls the matching
		// resolver from gencli/config.gen.go, which prefers the CLI value when the flag was
		// set on the command line and otherwise falls back to env/config in declared order.
		"resolveFlagValue": func(f cobraFlagEntry) string {
			if len(f.AltSources) == 0 {
				return plainCobraFlagExpr(f)
			}
			resolver, ok := cobraCliAltSourceResolvers[f.GoType]
			if !ok {
				return plainCobraFlagExpr(f)
			}
			expr := fmt.Sprintf("%s(c.Flags(), %q, %s)", resolver, f.FlagName, gocommon.FormatAltSources(f.AltSources))
			return castCobraFlagExpr(f, expr)
		},
	}
}

// plainCobraFlagExpr returns the expression for a flag with no alternative sources: the bound
// variable, cast to its generated choices type when one exists.
func plainCobraFlagExpr(f cobraFlagEntry) string {
	return castCobraFlagExpr(f, f.VarName)
}

// castCobraFlagExpr converts expr to the flag's generated choices type: a plain conversion for a
// scalar flag, or the generated parse<Type>Slice helper for a variadic one.
func castCobraFlagExpr(f cobraFlagEntry, expr string) string {
	switch {
	case f.TypeName == "":
		return expr
	case f.IsVariadic:
		return fmt.Sprintf("parse%sSlice(%s)", f.TypeName, expr)
	default:
		return fmt.Sprintf("%s(%s)", f.TypeName, expr)
	}
}

// cobraCliAltSourceResolvers maps a Go flag type to the generated resolver function in
// gencli/config.gen.go that falls back to alternative sources when the flag is not set.
var cobraCliAltSourceResolvers = map[string]string{
	"string":    "resolveStringFlag",
	"int64":     "resolveInt64Flag",
	"bool":      "resolveBoolFlag",
	"float64":   "resolveFloat64Flag",
	"[]string":  "resolveStringSliceFlag",
	"[]int64":   "resolveInt64SliceFlag",
	"[]bool":    "resolveBoolSliceFlag",
	"[]float64": "resolveFloat64SliceFlag",
}

// cobraBindFn returns the cobra Flags() method name for the given spec type and variadic flag.
// Always returns the 'P' variant so that a shorthand alias can be supplied as the third argument.
func cobraBindFn(t string, variadic bool) string {
	if variadic {
		switch t {
		case "integer":
			return "Int64SliceVarP"
		case "boolean":
			return "BoolSliceVarP"
		case "number":
			return "Float64SliceVarP"
		default:
			return "StringArrayVarP"
		}
	}
	switch t {
	case "count":
		return "CountVarP"
	case "integer":
		return "Int64VarP"
	case "boolean":
		return "BoolVarP"
	case "number":
		return "Float64VarP"
	default:
		return "StringVarP"
	}
}

// cobraDefaultVal returns the Go literal for the default value of a cobra flag.
func cobraDefaultVal(val any, t string, variadic bool) string {
	switch v := val.(type) {
	case string:
		return fmt.Sprintf("\"%s\"", strings.ReplaceAll(fmt.Sprintf("%s", val), "\"", "\\\""))
	case int, int32, int64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		return fmt.Sprintf("%t", val)
	case []string:
		parts := make([]string, len(v))
		for i, s := range v {
			parts[i] = fmt.Sprintf("\"%s\"", strings.ReplaceAll(s, "\"", "\\\""))
		}
		return "[]string{" + strings.Join(parts, ", ") + "}"
	case []int64:
		parts := make([]string, len(v))
		for i, n := range v {
			parts[i] = strconv.FormatInt(n, 10)
		}
		return "[]int64{" + strings.Join(parts, ", ") + "}"
	case []float64:
		parts := make([]string, len(v))
		for i, f := range v {
			parts[i] = strconv.FormatFloat(f, 'f', -1, 64)
		}
		return "[]float64{" + strings.Join(parts, ", ") + "}"
	case []bool:
		parts := make([]string, len(v))
		for i, b := range v {
			parts[i] = strconv.FormatBool(b)
		}
		return "[]bool{" + strings.Join(parts, ", ") + "}"
	}

	// no default was provided in the spec, use a zero value for cobra

	if variadic {
		switch t {
		case "integer":
			return "[]int64{}"
		case "boolean":
			return "[]bool{}"
		case "number":
			return "[]float64{}"
		default:
			return "[]string{}"
		}
	}

	switch t {
	case "integer", "count":
		return "0"
	case "boolean":
		return "false"
	case "number":
		return "0"
	default:
		return `""`
	}
}

func cobraBounds(f cobraFlagEntry) (int, int) { return f.MinItems, f.MaxItems }
