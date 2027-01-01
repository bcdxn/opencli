// Package urfavecli generates a CLI for the github.com/urfave/cli/v3 framework.
package urfavecli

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

// urfaveCliAllCommandsTmplData is the template data passed to gencli/* templates.
type urfaveCliAllCommandsTmplData struct {
	gocommon.ProgramData
	GlobalFlags []urfaveCliFlagEntry
	// HasPassthroughArgs is true if any command declares a passthrough argument. urfave/cli drops the
	// `--` terminator from its arguments, so run.gen.go then records where it was.
	HasPassthroughArgs bool
}

// hasCountFlag reports whether any of the flags is a count flag.
func hasCountFlag(flags []urfaveCliFlagEntry) bool {
	for _, f := range flags {
		if f.IsCount {
			return true
		}
	}
	return false
}

// urfaveCliCommandFileTmplData is the template data passed to command.tmpl.
// All generated files belong to package gencli, so no cross-package imports are needed.
type urfaveCliCommandFileTmplData struct {
	gocommon.CommandData
	GoFlags     []urfaveCliFlagEntry
	GlobalFlags []urfaveCliFlagEntry // non-help/version global flags, shared by all leaf commands
	// UseShortOptionHandling is set on the root command when any flag is a count flag. urfave/cli only
	// splits clustered short flags such as `-vvv` when the root command opts in.
	UseShortOptionHandling bool
}

// urfaveCliFlagEntry describes how to bind a flag in a urfave command.
type urfaveCliFlagEntry struct {
	gocommon.FlagEntry
	UrfaveFlag string   // e.g. "cli.StringFlag", "cli.Int64Flag"
	Aliases    []string // all aliases (urfave uses Aliases []string, not separate shorthand)
	Accessor   string   // e.g. "String", "Int64", "Bool", "Float64", "StringSlice", etc.
	// CountVar is the Go variable a count flag is written to; package-level for global flags.
	// urfave/cli has no count flag type; a BoolFlag with Config.Count increments the variable on every
	// occurrence (`-vvv`).
	CountVar string
}

// newUrfaveCliFlagEntry builds the binding of a flag; typeName is its generated enum type, if any,
// and countVarPrefix starts the name of the variable a count flag is written to.
func newUrfaveCliFlagEntry(flag spec.FlagItem, typeName, countVarPrefix string) urfaveCliFlagEntry {
	entry := urfaveCliFlagEntry{
		FlagEntry:  gocommon.NewFlagEntry(flag, typeName),
		UrfaveFlag: urfaveCliFlagStruct(flag.Type, flag.Variadic),
		Aliases:    flag.Aliases,
		Accessor:   urfaveCliAccessor(flag.Type, flag.Variadic),
		CountVar:   countVarPrefix + naming.ToPascalCase(flag.Name) + "Count",
	}
	entry.Default = urfaveCliDefaultVal(flag.Default, flag.Type, flag.Variadic)
	return entry
}

//go:embed templates
var urfaveCliTemplateFiles embed.FS

func Generate(doc *spec.Document, opts *codegen.Options) (map[string][]byte, error) {
	program, err := codegen.NewProgramData(doc, opts)
	if err != nil {
		return nil, err
	}

	out := make(map[string][]byte)

	var leafCommands []gocommon.CmdEntry
	var cmdFiles []urfaveCliCommandFileTmplData

	rootCmd := doc.Commands
	walkUrfaveCliCmdTree(rootCmd, []string{}, program, &leafCommands, &cmdFiles)

	if rootCmd.Summary == "" {
		cmdFiles[0].Summary = doc.Info.Summary
	}
	if rootCmd.Description == "" {
		cmdFiles[0].Description = doc.Info.Description
	}

	var globalFlags []urfaveCliFlagEntry
	if doc.Global != nil {
		for _, flag := range doc.Global.Flags {
			if flag.Name == "help" || flag.Name == "version" {
				continue
			}

			// Choice-constrained globals get the same enum metadata as command flags so
			// that generated handlers validate both CLI values and alternative-sourced
			// resolved values with IsValid(). The GoType stays the base type (not the
			// enum name): it is used for resolver
			// lookup in resolveFlagValue, which keys on the base type ("string", "[]string",
			// "int64", ...). A variadic flag's struct field is a slice of the enum and its values
			// are converted with parse<Type>Slice, exactly as for command flags.
			typeName, choices := gocommon.GoFlagEnum(flag, program.BinaryPascal)
			entry := newUrfaveCliFlagEntry(flag, typeName, "globalFlag")
			entry.Choices = choices
			globalFlags = append(globalFlags, entry)
		}
	}

	allCmdsData := urfaveCliAllCommandsTmplData{
		ProgramData: gocommon.ProgramData{ProgramData: program, LeafCommands: leafCommands},
		GlobalFlags: globalFlags,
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
		allCmdsData.HasPassthroughArgs = allCmdsData.HasPassthroughArgs || cmdFile.HasPassthroughArg
	}
	anyCountFlag := hasCountFlag(globalFlags)
	for _, cmdFile := range cmdFiles {
		anyCountFlag = anyCountFlag || hasCountFlag(cmdFile.GoFlags)
	}
	cmdFiles[0].UseShortOptionHandling = anyCountFlag

	funcMap := urfaveCliTemplateFuncMap()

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
		{"gencli/run.gen.go", "templates/gencli/run.tmpl"},
	}...)
	for _, f := range gencliFiles {
		content, err := renderUrfaveCliTemplate(f.tmplPath, funcMap, allCmdsData)
		if err != nil {
			return nil, fmt.Errorf("rendering %s: %w", f.outPath, err)
		}
		formatted, err := format.Source(content)
		if err != nil {
			return nil, fmt.Errorf("formatting %s: %w\nsource:\n%s", f.outPath, err, content)
		}
		out[f.outPath] = formatted
	}

	for _, cmdFile := range cmdFiles {
		cmdFile.GlobalFlags = globalFlags
		content, err := renderUrfaveCliTemplate("templates/gencli/command.tmpl", funcMap, cmdFile)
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

// walkUrfaveCliCmdTree recursively collects template data for all commands in the tree.
func walkUrfaveCliCmdTree(
	cmd *spec.CommandItem,
	parentSegments []string,
	program codegen.ProgramData,
	leafCommands *[]gocommon.CmdEntry,
	cmdFiles *[]urfaveCliCommandFileTmplData,
) {
	segments := codegen.AppendSegment(parentSegments, cmd.Segment)
	cmdFile := urfaveCliCommandFileTmplData{CommandData: gocommon.NewCommandData(cmd, segments, program)}

	if !cmdFile.IsGroup {
		*leafCommands = append(*leafCommands, gocommon.NewCmdEntry(cmd, cmdFile.MethodName))
	}
	for _, flag := range cmd.Flags {
		typeName, _ := gocommon.GoFlagEnum(flag, cmdFile.MethodName)
		cmdFile.GoFlags = append(cmdFile.GoFlags, newUrfaveCliFlagEntry(flag, typeName, "flag"))
	}
	*cmdFiles = append(*cmdFiles, cmdFile)

	for _, subcmd := range cmd.Commands {
		walkUrfaveCliCmdTree(subcmd, segments, program, leafCommands, cmdFiles)
	}
}

func renderUrfaveCliTemplate(tmplPath string, funcMap template.FuncMap, data any) ([]byte, error) {
	content, err := urfaveCliTemplateFiles.ReadFile(tmplPath)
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

func urfaveCliTemplateFuncMap() template.FuncMap {
	return template.FuncMap{
		"goString": func(s string) string {
			return fmt.Sprintf("%q", s)
		},
		"hasDefault":       codegen.HasDefault,
		"goDefaultLiteral": gocommon.GoDefaultLiteral,
		"specFlagDefault":  func(e codegen.SpecFlagEntry) string { return urfaveCliDefaultVal(e.Default, e.Type, e.Variadic) },
		"flagChecks":       gocommon.GoFlagChecks,
		// flagGiven is how urfave/cli asks whether a flag was given on the command line
		"flagGiven": func(name string) string { return fmt.Sprintf("c.IsSet(%q)", name) },
		// hoistGlobals reports whether the handler must build the GlobalFlags literal as a local
		// before injecting it into context: when a global is choice-constrained (validated with
		// IsValid()).
		"hoistGlobals": func(flags []urfaveCliFlagEntry) bool {
			for _, f := range flags {
				if f.TypeName != "" || len(f.ChoiceLits) > 0 || gocommon.HasBounds(f.MinItems, f.MaxItems) {
					return true
				}
			}
			return false
		},
		"altSources":       gocommon.FormatAltSources,
		"specAltSources":   gocommon.FormatSpecAltSources,
		"requiredFlagHint": gocommon.RequiredFlagHint,
		"anyMustBeGiven":   gocommon.AnyMustBeGiven[urfaveCliFlagEntry],
		"anyFlagBounds": func(a, b []urfaveCliFlagEntry) bool {
			return gocommon.AnyBounds(a, urfaveBounds) || gocommon.AnyBounds(b, urfaveBounds)
		},
		"altKind":     gocommon.GoAltKind,
		"isSliceType": func(goType string) bool { return strings.HasPrefix(goType, "[]") },
		"resolveFlagValue": func(f urfaveCliFlagEntry) string {
			wrap := func(expr string) string {
				if f.TypeName == "" {
					return expr
				}
				if f.IsVariadic {
					return fmt.Sprintf("parse%sSlice(%s)", f.TypeName, expr)
				}
				return fmt.Sprintf("%s(%s)", f.TypeName, expr)
			}
			// Count flags are written to a variable by the flag's Config.Count.
			if f.IsCount {
				return f.CountVar
			}
			// No alternative sources — read the value straight from the CLI.
			if len(f.AltSources) == 0 {
				return wrap(fmt.Sprintf("c.%s(%q)", f.Accessor, f.FlagName))
			}
			// Alternative sources present — fall back to env/config only when the
			// flag was not provided on the command line (c.IsSet).
			resolver, ok := urfaveCliAltSourceResolvers[f.GoType]
			if !ok {
				return wrap(fmt.Sprintf("c.%s(%q)", f.Accessor, f.FlagName))
			}
			srcs := gocommon.FormatAltSources(f.AltSources)
			expr := fmt.Sprintf("%s(c.IsSet(%q), c.%s(%q), %s)", resolver, f.FlagName, f.Accessor, f.FlagName, srcs)
			return wrap(expr)
		},
	}
}

// urfaveCliAltSourceResolvers maps a Go flag type to the generated resolver
// function that falls back to alternative sources when the flag is not set.
var urfaveCliAltSourceResolvers = map[string]string{
	"string":    "resolveStringFlag",
	"int64":     "resolveInt64Flag",
	"bool":      "resolveBoolFlag",
	"float64":   "resolveFloat64Flag",
	"[]string":  "resolveStringSliceFlag",
	"[]int64":   "resolveInt64SliceFlag",
	"[]bool":    "resolveBoolSliceFlag",
	"[]float64": "resolveFloat64SliceFlag",
}

// urfaveCliFlagStruct returns the urfave/cli v3 flag struct type for the given spec type.
func urfaveCliFlagStruct(t string, variadic bool) string {
	if variadic {
		switch t {
		case "integer":
			return "cli.Int64SliceFlag"
		case "boolean":
			return "cli.BoolSliceFlag"
		case "number":
			return "cli.Float64SliceFlag"
		default:
			return "cli.StringSliceFlag"
		}
	}
	switch t {
	case "integer":
		return "cli.Int64Flag"
	case "boolean", "count":
		return "cli.BoolFlag"
	case "number":
		return "cli.Float64Flag"
	default:
		return "cli.StringFlag"
	}
}

// urfaveCliAccessor returns the method name to read a flag value from *cli.Command.
func urfaveCliAccessor(t string, variadic bool) string {
	if variadic {
		switch t {
		case "integer":
			return "Int64Slice"
		case "boolean":
			return "BoolSlice"
		case "number":
			return "Float64Slice"
		default:
			return "StringSlice"
		}
	}
	switch t {
	case "integer":
		return "Int64"
	case "boolean", "count":
		return "Bool"
	case "number":
		return "Float64"
	default:
		return "String"
	}
}

// urfaveCliZeroValue returns the Go zero-value expression for a flag type.
func urfaveCliZeroValue(t string, variadic bool) string {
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
	case "integer":
		return "0"
	case "boolean":
		return "false"
	case "number":
		return "0.0"
	default:
		return `""`
	}
}

// urfaveCliDefaultVal returns the Go literal for the default value of an urfave flag.
func urfaveCliDefaultVal(val any, t string, variadic bool) string {
	switch slice := val.(type) {
	// handle slice types first; the codec normalizes list defaults to these shapes
	case []string:
		var elems []string
		for _, v := range slice {
			elems = append(elems, fmt.Sprintf("%#v", v))
		}
		return fmt.Sprintf("[]string{%s}", strings.Join(elems, ", "))

	case []int64:
		var elems []string
		for _, v := range slice {
			elems = append(elems, strconv.FormatInt(v, 10))
		}
		return fmt.Sprintf("[]int64{%s}", strings.Join(elems, ", "))

	case []float64:
		var elems []string
		for _, v := range slice {
			elems = append(elems, strconv.FormatFloat(v, 'f', -1, 64))
		}
		return fmt.Sprintf("[]float64{%s}", strings.Join(elems, ", "))

	case []bool:
		var elems []string
		for _, v := range slice {
			elems = append(elems, strconv.FormatBool(v))
		}
		return fmt.Sprintf("[]bool{%s}", strings.Join(elems, ", "))
	// handle non-slice scalars; the codec normalizes these to string/int64/float64/bool
	case string:
		return fmt.Sprintf("%q", val)
	case int, int32, int64, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		return fmt.Sprintf("%t", val)
	case nil:
		return urfaveCliZeroValue(t, variadic)

	default:
		// should never panic because the codec normalizes defaults before generation is run
		panic(fmt.Sprintf("unsupported type: must be a slice of string, int64, float64, or bool - %T", val))
	}
}

func urfaveBounds(f urfaveCliFlagEntry) (int, int) { return f.MinItems, f.MaxItems }
