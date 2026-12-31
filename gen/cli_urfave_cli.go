package gen

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/bcdxn/opencli/spec"
)

// urfaveCliAllCommandsTmplData is the template data passed to urfave gencli/* templates.
type urfaveCliAllCommandsTmplData struct {
	ModuleVersion string
	Binary        string
	BinaryPascal  string
	LeafCommands  []cliCmdEntry
	ExitCodes     []spec.ExitCode
	ExitCodeVals  exitCodeValues
	GlobalFlags   []urfaveCliFlagEntry
	// SpecGlobalFlags are the global flags that help documents.
	SpecGlobalFlags []specFlagEntry
	// Config file paths from global.config (only formats that are declared)
	ConfigJSON string
	ConfigTOML string
	ConfigYAML string
	// HasAltSources is true if any flag declares an alternative source, which
	// requires emitting gencli/config.gen.go and calling loadConfig at startup.
	HasAltSources bool
	// HasRequiredFlags is true if any flag is required with no default, in which case errors.gen.go
	// includes the helper that reports every missing required flag at once.
	HasRequiredFlags bool
	// HasFileAltSource is true if any flag declares a $FILE alternative source,
	// which requires the generated config code to import a JSONPath library.
	HasFileAltSource bool
	// HasPassthroughArgs is true if any command declares a passthrough argument. urfave/cli drops the
	// `--` terminator from its arguments, so run.gen.go then records where it was.
	HasPassthroughArgs bool
	// HasValueHelpers is true if any positional argument is an integer, number or boolean, or such a
	// flag has choices: the helpers in gencli/values.gen.go parse and check them.
	HasValueHelpers bool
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
// All generated urfave files belong to package gencli, so no cross-package imports are needed.
type urfaveCliCommandFileTmplData struct {
	commandFileCoreTmplData
	PackageName  string // always "gencli"
	ChildImports []subCmdImport
	UrfaveArgs   []urfaveCliArgEntry
	UrfaveFlags  []urfaveCliFlagEntry
	GlobalFlags  []urfaveCliFlagEntry // non-help/version global flags, shared by all leaf commands
	// HasPassthroughArg / HasPositionalArg describe the command's arguments so the generated
	// action only declares the variables it uses.
	HasPassthroughArg bool
	HasPositionalArg  bool
	// MaxPositional is how many positional values the command accepts; with HasVariadicPositional
	// any number is accepted. Values beyond that are rejected as unknown arguments.
	MaxPositional         int
	HasVariadicPositional bool
	// HasRequiredPositionalArg is true when at least one positional argument is required.
	HasRequiredPositionalArg bool
	// UseShortOptionHandling is set on the root command when any flag is a count flag. urfave/cli only
	// splits clustered short flags such as `-vvv` when the root command opts in.
	UseShortOptionHandling bool
}

// urfaveCliArgEntry describes how to bind a positional argument in an urfave command.
type urfaveCliArgEntry struct {
	Name       string // the argument's name in the spec, used in error messages
	FieldName  string
	Position   int // index among the positional arguments (passthrough arguments are not positional)
	IsRequired bool
	TypeName   string // non-empty when the struct field uses a generated type (needs cast)
	IsVariadic bool   // collects every remaining positional value
	// IsPassthrough marks an argument collected from everything after the `--` terminator.
	IsPassthrough bool
	// DefaultLit is the Go literal of the argument's default, used when it is not given on the command
	// line; empty when there is none. It has the argument's own type.
	DefaultLit string
	// ParseFn is the generated function that parses a typed (integer, number or boolean) argument from
	// its text, and Expected the hint appended to the error for a bad value; both are empty for a
	// string argument. ChoiceLits are the Go literals the parsed value must be one of (when it has choices).
	ParseFn    string
	Expected   string
	ChoiceLits []string
}

// urfaveCliFlagEntry describes how to bind a flag in an urfave command.
// AltSources reuses spec.AlternativeSource directly (no need for a parallel type).
type urfaveCliFlagEntry struct {
	FieldName  string
	FlagName   string
	GoType     string
	UrfaveFlag string // e.g. "cli.StringFlag", "cli.Int64Flag"
	Default    string // Go literal for the default value
	Summary    string
	TypeName   string // non-empty when the struct field uses a generated type (needs cast)
	IsVariadic bool   // repeatable flag; with TypeName the field is a slice of that type
	// ChoiceLits are the Go literals an integer, number or boolean flag must be one of; empty otherwise.
	ChoiceLits []string
	Choices    []cliChoiceEntry
	Aliases    []string // all aliases (urfave uses Aliases []string, not separate shorthand)
	Accessor   string   // e.g. "String", "Int64", "Bool", "Float64", "StringSlice", etc.
	AltSources []spec.AlternativeSource
	// IsCount is true for `count` flags. urfave/cli has no count flag type; a BoolFlag with
	// Config.Count increments the variable named by CountVar on every occurrence (`-vvv`).
	IsCount  bool
	CountVar string // Go variable the count is written to; package-level for global flags
	// MustBeGiven is true for a required flag with no default: the command line (or, when it has
	// alternative sources, one of them) has to supply a value.
	MustBeGiven bool
}

//go:embed templates/code/urfavecli
var urfaveCliTemplateFiles embed.FS

func genCLIUrfaveCli(doc *spec.Document, opts *genCLIOptions) (map[string][]byte, error) {
	exitCodes, exitCodeVals, err := resolveExitCodes(doc)
	if err != nil {
		return nil, err
	}

	out := make(map[string][]byte)

	binary := doc.Info.Binary
	binaryPascal := toPascalCase(binary)

	var leafCommands []cliCmdEntry
	var cmdFiles []urfaveCliCommandFileTmplData

	rootCmd := doc.Commands
	walkUrfaveCliCmdTree(doc, rootCmd, binary, binaryPascal, opts.ModuleVersion, []string{}, &leafCommands, &cmdFiles)

	if rootCmd.Summary == "" {
		cmdFiles[0].Summary = doc.Info.Summary
	}
	if rootCmd.Description == "" {
		cmdFiles[0].Description = doc.Info.Description
	}

	var globalFlags []urfaveCliFlagEntry
	var configJSON, configTOML, configYAML string
	if doc.Global != nil {
		configJSON = doc.Global.Config.JSON
		configTOML = doc.Global.Config.TOML
		configYAML = doc.Global.Config.YAML
		for _, flag := range doc.Global.Flags {
			if flag.Name == "help" || flag.Name == "version" {
				continue
			}

			// Choice-constrained globals get the same enum metadata as command flags so
			// that generated handlers validate both CLI values and alternative-sourced
			// resolved values with IsValid(). The GoType stays the base type (not the
			// enum name): it is used for resolver lookup in resolveFlagValue, which keys
			// on the base type ("string", "[]string", "int64", ...). A variadic flag's struct
			// field is a slice of the enum and its values are converted with parse<Type>Slice,
			// exactly as for command flags.
			flagTypeName := ""
			var choices []cliChoiceEntry
			if len(flag.Choices) > 0 && (flag.Type == "string" || flag.Type == "") {
				flagTypeName = binaryPascal + toPascalCase(flag.Name)
				choices = goChoiceEntries(flag.Choices, flagTypeName)
			}

			globalFlags = append(globalFlags, urfaveCliFlagEntry{
				FieldName:   toPascalCase(flag.Name),
				FlagName:    flag.Name,
				GoType:      toGoType(flag.Type, flag.Variadic),
				UrfaveFlag:  urfaveCliFlagStruct(flag.Type, flag.Variadic),
				Default:     urfaveCliDefaultVal(flag.Default, flag.Type, flag.Variadic),
				Summary:     flag.Summary,
				TypeName:    flagTypeName,
				IsVariadic:  flag.Variadic,
				ChoiceLits:  goFlagChoiceLits(flag),
				Choices:     choices,
				Aliases:     flag.Aliases,
				Accessor:    urfaveCliAccessor(flag.Type, flag.Variadic),
				AltSources:  flag.AltSources,
				IsCount:     flag.IsCount(),
				MustBeGiven: flag.Required && flag.Default == nil,
				CountVar:    "globalFlag" + toPascalCase(flag.Name) + "Count",
			})
		}
	}

	// Track alternative-source usage across all flags so we know whether to emit
	// gencli/config.gen.go (and call loadConfig from run.tmpl). A $FILE source
	// additionally requires the generated config code to import a JSONPath library.
	hasAltSources, hasFileAltSource := scanUrfaveCliAltSources(globalFlags)
	anyCountFlag := hasCountFlag(globalFlags)
	anyPassthroughArg, anyTypedArg := false, anyChoiceLits(globalFlags, func(f urfaveCliFlagEntry) []string { return f.ChoiceLits })
	for i := range cmdFiles {
		cmdHasAlt, cmdHasFile := scanUrfaveCliAltSources(cmdFiles[i].UrfaveFlags)
		hasAltSources = hasAltSources || cmdHasAlt
		hasFileAltSource = hasFileAltSource || cmdHasFile
		anyCountFlag = anyCountFlag || hasCountFlag(cmdFiles[i].UrfaveFlags)
		anyPassthroughArg = anyPassthroughArg || cmdFiles[i].HasPassthroughArg
		for _, arg := range cmdFiles[i].UrfaveArgs {
			anyTypedArg = anyTypedArg || arg.ParseFn != ""
		}
		anyTypedArg = anyTypedArg || anyChoiceLits(cmdFiles[i].UrfaveFlags, func(f urfaveCliFlagEntry) []string { return f.ChoiceLits })
	}
	cmdFiles[0].UseShortOptionHandling = anyCountFlag
	hasRequiredFlags := anyUrfaveMustBeGiven(globalFlags)
	for i := range cmdFiles {
		hasRequiredFlags = hasRequiredFlags || anyUrfaveMustBeGiven(cmdFiles[i].UrfaveFlags)
	}

	allCmdsData := urfaveCliAllCommandsTmplData{
		ModuleVersion:      opts.ModuleVersion,
		HasRequiredFlags:   hasRequiredFlags,
		Binary:             binary,
		BinaryPascal:       binaryPascal,
		LeafCommands:       leafCommands,
		ExitCodes:          exitCodes,
		ExitCodeVals:       exitCodeVals,
		GlobalFlags:        globalFlags,
		SpecGlobalFlags:    specGlobalFlagEntries(doc, newSpecFlagEntry),
		ConfigJSON:         configJSON,
		ConfigTOML:         configTOML,
		ConfigYAML:         configYAML,
		HasAltSources:      hasAltSources,
		HasFileAltSource:   hasFileAltSource,
		HasPassthroughArgs: anyPassthroughArg,
		HasValueHelpers:    anyTypedArg,
	}

	funcMap := urfaveCliTemplateFuncMap()

	type gencliFile struct {
		outPath  string
		tmplPath string
	}
	gencliFiles := []gencliFile{
		{"gencli/actions.gen.go", "templates/code/urfavecli/gencli/actions.tmpl"},
		// Only emitted when at least one flag declares alternative sources, so that
		// specs without this feature produce no extra files or imports.
	}
	if hasAltSources {
		gencliFiles = append(gencliFiles, gencliFile{"gencli/config.gen.go", "templates/code/urfavecli/gencli/config.tmpl"})
	}
	// Only emitted when a positional argument is an integer, number or boolean, or such a flag has choices.
	if allCmdsData.HasValueHelpers {
		gencliFiles = append(gencliFiles, gencliFile{"gencli/values.gen.go", "templates/code/urfavecli/gencli/values.tmpl"})
	}
	gencliFiles = append(gencliFiles, []gencliFile{
		{"gencli/errors.gen.go", "templates/code/urfavecli/gencli/errors.tmpl"},
		{"gencli/help.gen.go", "templates/code/urfavecli/gencli/help.tmpl"},
		{"gencli/iostreams.gen.go", "templates/code/urfavecli/gencli/iostreams.tmpl"},
		{"gencli/params.gen.go", "templates/code/urfavecli/gencli/params.tmpl"},
		{"gencli/run.gen.go", "templates/code/urfavecli/gencli/run.tmpl"},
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
		content, err := renderUrfaveCliTemplate("templates/code/urfavecli/gencli/command.tmpl", funcMap, cmdFile)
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

// scanUrfaveCliAltSources reports whether any flag in the slice declares an
// alternative source (hasAlt), and specifically whether any of them is a $FILE
// source (hasFile). A $FILE source requires the generated config code to import
// a JSONPath library.
func scanUrfaveCliAltSources(flags []urfaveCliFlagEntry) (hasAlt, hasFile bool) {
	for _, f := range flags {
		if len(f.AltSources) > 0 {
			hasAlt = true
		}
		for _, src := range f.AltSources {
			if src.Type == "$FILE" {
				hasFile = true
			}
		}
	}
	return hasAlt, hasFile
}

// walkUrfaveCliCmdTree recursively collects template data for all commands in the tree.
func walkUrfaveCliCmdTree(
	doc *spec.Document,
	cmd *spec.CommandItem,
	binary, binaryPascal string,
	moduleVersion string,
	parentSegments []string,
	leafCommands *[]cliCmdEntry,
	cmdFiles *[]urfaveCliCommandFileTmplData,
) {
	segments := appendSegment(parentSegments, cmd.Segment)

	isGroup := cmd.Kind == spec.CommandKindGroup || len(cmd.Commands) > 0
	cmdCore := buildCommandFileCore(
		cmd.Segment,
		cmd.Summary,
		cmd.Description,
		cmd.Aliases,
		cmd.Hidden,
		cmd.VisibleChildren,
		cmd.VisibleArgs,
		cmd.VisibleFlags,
		cmd.CommandModifiers,
		cmd.ArgsModifiers,
		cmd.FlagsModifiers,
		cmd.PassthroughArgsModifiers,
		segments,
		binary,
		binaryPascal,
		moduleVersion,
		len(parentSegments) == 0,
		isGroup,
	)
	methodName := cmdCore.MethodName

	if !isGroup {
		entry := cliCmdEntry{
			MethodName:    methodName,
			ArgsTypeName:  methodName + "Args",
			FlagsTypeName: methodName + "Flags",
		}
		for _, arg := range cmd.Args {
			fe := cliFieldEntry{
				FieldName: toPascalCase(arg.Name),
				GoType:    goArgGoType(arg),
			}
			if goArgIsEnum(arg) {
				fe.TypeName = methodName + toPascalCase(arg.Name)
				fe.GoType = goArgFieldType(arg, fe.TypeName)
				fe.Choices = goChoiceEntries(arg.Choices, fe.TypeName)
			}
			entry.Args = append(entry.Args, fe)
		}

		for _, flag := range cmd.Flags {
			fe := cliFieldEntry{
				FieldName: toPascalCase(flag.Name),
				GoType:    toGoType(flag.Type, flag.Variadic),
			}
			if len(flag.Choices) > 0 && (flag.Type == "string" || flag.Type == "") {
				fe.TypeName = methodName + toPascalCase(flag.Name)
				fe.GoType = fe.TypeName
				if flag.Variadic {
					fe.GoType = "[]" + fe.TypeName
					fe.IsVariadic = true
				}
				fe.Choices = goChoiceEntries(flag.Choices, fe.TypeName)
			}
			entry.Flags = append(entry.Flags, fe)
		}

		*leafCommands = append(*leafCommands, entry)
	}

	var specArgs []specArgEntry
	var specFlags []specFlagEntry
	var urfaveArgs []urfaveCliArgEntry
	var urfaveFlags []urfaveCliFlagEntry

	positions := positionalArgIndexes(cmd.Args)
	hasPassthroughArg, hasPositionalArg, hasRequiredPositionalArg := false, false, false
	maxPositional, hasVariadicPositional := 0, false
	for i, arg := range cmd.Args {
		argTypeName := ""
		if goArgIsEnum(arg) {
			argTypeName = methodName + toPascalCase(arg.Name)
		}
		parseFn, parseExpected := goArgParse(arg)
		specArgs = append(specArgs, specArgEntry{Name: arg.Name, Summary: arg.Summary, Default: specArgDefault(arg)})
		urfaveArgs = append(urfaveArgs, urfaveCliArgEntry{
			Name:          arg.Name,
			FieldName:     toPascalCase(arg.Name),
			Position:      positions[i],
			IsRequired:    arg.Required,
			TypeName:      argTypeName,
			IsVariadic:    arg.Variadic && !arg.Passthrough,
			IsPassthrough: arg.Passthrough,
			DefaultLit:    goArgDefaultLit(arg),
			ParseFn:       parseFn,
			Expected:      parseExpected,
			ChoiceLits:    goArgChoiceLits(arg),
		})
		hasPassthroughArg = hasPassthroughArg || arg.Passthrough
		hasPositionalArg = hasPositionalArg || !arg.Passthrough
		if !arg.Passthrough {
			maxPositional++
			hasVariadicPositional = hasVariadicPositional || arg.Variadic
		}
		hasRequiredPositionalArg = hasRequiredPositionalArg || (arg.Required && !arg.Passthrough)
	}

	for _, flag := range cmd.Flags {
		flagTypeName := ""
		if len(flag.Choices) > 0 && (flag.Type == "string" || flag.Type == "") {
			flagTypeName = methodName + toPascalCase(flag.Name)
		}
		specFlags = append(specFlags, newSpecFlagEntry(flag))
		urfaveFlags = append(urfaveFlags, urfaveCliFlagEntry{
			FieldName:   toPascalCase(flag.Name),
			FlagName:    flag.Name,
			GoType:      toGoType(flag.Type, flag.Variadic),
			UrfaveFlag:  urfaveCliFlagStruct(flag.Type, flag.Variadic),
			Default:     urfaveCliDefaultVal(flag.Default, flag.Type, flag.Variadic),
			Summary:     flag.Summary,
			TypeName:    flagTypeName,
			IsVariadic:  flag.Variadic,
			ChoiceLits:  goFlagChoiceLits(flag),
			Aliases:     flag.Aliases,
			Accessor:    urfaveCliAccessor(flag.Type, flag.Variadic),
			AltSources:  flag.AltSources,
			IsCount:     flag.IsCount(),
			MustBeGiven: flag.Required && flag.Default == nil,
			CountVar:    "flag" + toPascalCase(flag.Name) + "Count",
		})
	}

	childImports := urfaveBuildChildImports(cmd.Commands, segments)
	cmdCore.FuncName = commandFuncName(segments)
	cmdCore.SpecFuncName = getSpecFuncName(segments)
	cmdCore.OutPath = commandOutPath(segments)
	cmdCore.CommandLine = strings.Join(segments, " ")
	cmdCore.SpecArgs = specArgs
	cmdCore.SpecFlags = specFlags

	cmdFile := urfaveCliCommandFileTmplData{
		commandFileCoreTmplData:  cmdCore,
		PackageName:              "gencli",
		ChildImports:             childImports,
		UrfaveArgs:               urfaveArgs,
		HasPassthroughArg:        hasPassthroughArg,
		HasPositionalArg:         hasPositionalArg,
		MaxPositional:            maxPositional,
		HasVariadicPositional:    hasVariadicPositional,
		HasRequiredPositionalArg: hasRequiredPositionalArg,
		UrfaveFlags:              urfaveFlags,
	}
	*cmdFiles = append(*cmdFiles, cmdFile)

	for _, subcmd := range cmd.Commands {
		walkUrfaveCliCmdTree(doc, subcmd, binary, binaryPascal, moduleVersion, segments, leafCommands, cmdFiles)
	}
}

// urfaveBuildChildImports returns same-package call stubs for each direct child command.
func urfaveBuildChildImports(cmds []*spec.CommandItem, parentSegments []string) []subCmdImport {
	var imports []subCmdImport
	for _, cmd := range cmds {
		childSegments := make([]string, len(parentSegments)+1)
		copy(childSegments, parentSegments)
		childSegments[len(parentSegments)] = cmd.Segment
		imports = append(imports, subCmdImport{
			FuncName: commandFuncName(childSegments),
			Segment:  cmd.Segment,
			Summary:  cmd.Summary,
		})
	}
	return imports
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
		"hasDefault":       hasDefault,
		"goDefaultLiteral": goDefaultLiteral,
		"specFlagDefault":  func(e specFlagEntry) string { return urfaveCliDefaultVal(e.Default, e.Type, e.Variadic) },
		// hasChoiceGlobals reports whether any global flag is choice-constrained, in which case the
		// handler must hoist the GlobalFlags literal into a local so each entry can be validated
		// with IsValid() before being injected into context. Specs without such flags keep the
		// compact inline form.
		// hoistGlobals reports whether the handler must build the GlobalFlags literal as a local
		// before injecting it into context: when a global is choice-constrained (validated with
		// IsValid()).
		"hoistGlobals": func(flags []urfaveCliFlagEntry) bool {
			for _, f := range flags {
				if f.TypeName != "" || len(f.ChoiceLits) > 0 {
					return true
				}
			}
			return false
		},
		"altSources":       formatAltSources,
		"specAltSources":   formatSpecAltSources,
		"requiredFlagHint": requiredFlagHint,
		"anyMustBeGiven":   func(a, b []urfaveCliFlagEntry) bool { return anyUrfaveMustBeGiven(a) || anyUrfaveMustBeGiven(b) },
		"altKind":          goAltKind,
		"isSliceType":      func(goType string) bool { return strings.HasPrefix(goType, "[]") },
		"hasChoiceGlobals": func(flags []urfaveCliFlagEntry) bool {
			for _, f := range flags {
				if f.TypeName != "" {
					return true
				}
			}
			return false
		},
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
			srcs := formatAltSources(f.AltSources)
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

// formatAltSources formats a slice of spec.AlternativeSource as a Go composite
// literal of the generated AltSource type, for use in generated template code.
func formatAltSources(sources []spec.AlternativeSource) string {
	if len(sources) == 0 {
		return "nil"
	}
	var parts []string
	for _, s := range sources {
		parts = append(parts, fmt.Sprintf("{Type: %q, Property: %q}", s.Type, s.Property))
	}
	return fmt.Sprintf("[]AltSource{%s}", strings.Join(parts, ", "))
}

// anyUrfaveMustBeGiven reports whether any flag is required with no default.
func anyUrfaveMustBeGiven(flags []urfaveCliFlagEntry) bool {
	for _, f := range flags {
		if f.MustBeGiven {
			return true
		}
	}
	return false
}
