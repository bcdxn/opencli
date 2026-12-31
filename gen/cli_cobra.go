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

// cliAllCommandsTmplData is the template data passed to gencli/* templates.
type cliAllCommandsTmplData struct {
	ModuleVersion string
	Binary        string
	BinaryPascal  string
	LeafCommands  []cliCmdEntry
	ExitCodes     []spec.ExitCode
	ExitCodeVals  exitCodeValues
	GlobalFlags   []cobraFlagEntry
	// SpecGlobalFlags are the global flags that help documents.
	SpecGlobalFlags []specFlagEntry
	// Config file paths from global.config (only formats that are declared)
	ConfigJSON string
	ConfigTOML string
	ConfigYAML string
	// HasAltSources is true if any flag declares an alternative source, which
	// requires emitting gencli/config.gen.go and calling loadConfig at startup.
	HasAltSources bool
	// HasShortAliases is true if any flag has more than one single-character alias, in which case
	// run.gen.go includes the helper that binds the additional shorthands.
	HasShortAliases bool
	// HasRequiredFlags is true if any flag is required with no default, in which case errors.gen.go
	// includes the helper that reports every missing required flag at once.
	HasRequiredFlags bool
	// HasFileAltSource is true if any flag declares a $FILE alternative source,
	// which requires the generated config code to import a JSONPath library.
	HasFileAltSource bool
	// HasValueHelpers is true if any positional argument is an integer, number or boolean, or such a
	// flag has choices: the helpers in gencli/values.gen.go parse and check them.
	HasValueHelpers bool
}

// cliCmdEntry holds the pre-computed template data for a single leaf command.
type cliCmdEntry struct {
	MethodName    string
	ArgsTypeName  string
	FlagsTypeName string
	Args          []cliFieldEntry
	Flags         []cliFieldEntry
}

// cliFieldEntry holds the pre-computed template data for a single arg/flag struct field.
type cliFieldEntry struct {
	FieldName string
	GoType    string
	TypeName  string // generated type name when Choices is non-empty
	Choices   []cliChoiceEntry
	// IsVariadic marks a repeatable flag; its field is a slice of TypeName.
	IsVariadic bool
}

// cliChoiceEntry holds a single enumerated choice for a generated string type.
type cliChoiceEntry struct {
	ConstName string // e.g. "PetstorePetAddStatusAvailable"
	Value     string // e.g. "available"
}

// cobraCommandFileTmplData is the template data passed to command.tmpl.
// All generated cobra files belong to package gencli, so no cross-package imports are needed.
type cobraCommandFileTmplData struct {
	commandFileCoreTmplData
	PackageName  string // always "gencli"
	ChildImports []subCmdImport
	CobraArgs    []cobraArgEntry
	CobraFlags   []cobraFlagEntry
	GlobalFlags  []cobraFlagEntry // non-help/version global flags, shared by all leaf commands
	// HasPassthroughArg / HasPositionalArg describe the command's arguments so the generated
	// RunE only declares the variables it uses.
	HasPassthroughArg bool
	HasPositionalArg  bool
	// MaxPositional is how many positional values the command accepts; with HasVariadicPositional
	// any number is accepted. Values beyond that are rejected as unknown arguments.
	MaxPositional         int
	HasVariadicPositional bool
	// HasRequiredPositionalArg is true when at least one positional argument is required.
	HasRequiredPositionalArg bool
}

// subCmdImport holds data needed to call a child command constructor (same package, no import).
type subCmdImport struct {
	FuncName string // NewCmdPet, NewCmdPetAdd, ...
	Segment  string // original segment name, for getSpec*Cmd
	Summary  string // for getSpec*Cmd
}

// cobraArgEntry describes how to bind a positional argument in a cobra command.
type cobraArgEntry struct {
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

// cobraFlagEntry describes how to bind a flag in a cobra command.
type cobraFlagEntry struct {
	FieldName   string
	VarName     string
	FlagName    string
	GoType      string
	CobraBindFn string
	Default     string
	Summary     string
	TypeName    string // non-empty when the struct field uses a generated type (needs cast)
	IsVariadic  bool   // repeatable flag; with TypeName the field is a slice of that type
	// ChoiceLits are the Go literals an integer, number or boolean flag must be one of; empty otherwise.
	ChoiceLits   []string
	Choices      []cliChoiceEntry
	Shorthand    string   // first single-char alias, or empty string (pflag supports exactly one)
	ExtraShorts  []string // additional single-char aliases; bound as hidden flags sharing the flag's value
	ExtraAliases []string // long (multi-char) aliases; mapped via SetNormalizeFunc
	AltSources   []spec.AlternativeSource
	// IsCount is true for `count` flags, which pflag binds with CountVarP (no default argument).
	IsCount bool
	// MustBeGiven is true for a required flag with no default: the command line (or, when it has
	// alternative sources, one of them) has to supply a value.
	MustBeGiven bool
}

//go:embed templates/code/cobra
var cobraTemplateFiles embed.FS

func genCLICobra(doc *spec.Document, opts *genCLIOptions) (map[string][]byte, error) {
	exitCodes, exitCodeVals, err := resolveExitCodes(doc)
	if err != nil {
		return nil, err
	}

	out := make(map[string][]byte)

	binary := doc.Info.Binary
	binaryPascal := toPascalCase(binary)

	var leafCommands []cliCmdEntry
	var cmdFiles []cobraCommandFileTmplData

	rootCmd := doc.Commands
	walkCmdTree(doc, rootCmd, binary, binaryPascal, opts.ModuleVersion, []string{}, &leafCommands, &cmdFiles)

	if rootCmd.Summary == "" {
		cmdFiles[0].Summary = doc.Info.Summary
	}
	if rootCmd.Description == "" {
		cmdFiles[0].Description = doc.Info.Description
	}

	var globalFlags []cobraFlagEntry
	configJSON, configTOML, configYAML := "", "", ""
	if doc.Global != nil {
		configJSON = doc.Global.Config.JSON
		configTOML = doc.Global.Config.TOML
		configYAML = doc.Global.Config.YAML
		for _, flag := range doc.Global.Flags {
			if flag.Name == "help" || flag.Name == "version" {
				continue
			}
			shorthand, extraShorts, extraAliases := cobraSplitAliases(flag.Aliases)

			// Choice-constrained globals get the same enum metadata as command flags so
			// that generated handlers validate both CLI values and alternative-sourced
			// resolved values with IsValid(). The GoType stays the base type (not the
			// enum name): it is used for pflag binding in run.tmpl and for resolver
			// lookup in resolveFlagValue, which keys on the base type ("string", "[]string",
			// "int64", ...). A variadic flag's struct field is a slice of the enum and its values
			// are converted with parse<Type>Slice, exactly as for command flags.
			flagTypeName := ""
			var choices []cliChoiceEntry
			if len(flag.Choices) > 0 && (flag.Type == "string" || flag.Type == "") {
				flagTypeName = binaryPascal + toPascalCase(flag.Name)
				choices = goChoiceEntries(flag.Choices, flagTypeName)
			}

			globalFlags = append(globalFlags, cobraFlagEntry{
				FieldName:    toPascalCase(flag.Name),
				VarName:      "flag" + toPascalCase(flag.Name),
				FlagName:     flag.Name,
				GoType:       toGoType(flag.Type, flag.Variadic),
				CobraBindFn:  cobraBindFn(flag.Type, flag.Variadic),
				Default:      cobraDefaultVal(flag.Default, flag.Type, flag.Variadic),
				Summary:      flag.Summary,
				TypeName:     flagTypeName,
				IsVariadic:   flag.Variadic,
				ChoiceLits:   goFlagChoiceLits(flag),
				Choices:      choices,
				Shorthand:    shorthand,
				ExtraShorts:  extraShorts,
				ExtraAliases: extraAliases,
				AltSources:   flag.AltSources,
				IsCount:      flag.IsCount(),
				MustBeGiven:  flag.Required && flag.Default == nil,
			})
		}
	}

	// Track alternative-source usage across all flags so we know whether to emit
	// gencli/config.gen.go (and call loadConfig from run.tmpl). A $FILE source
	// additionally requires the generated config code to import a JSONPath library.
	hasAltSources, hasFileAltSource := scanCobraAltSources(globalFlags)
	for i := range cmdFiles {
		cmdHasAlt, cmdHasFile := scanCobraAltSources(cmdFiles[i].CobraFlags)
		hasAltSources = hasAltSources || cmdHasAlt
		hasFileAltSource = hasFileAltSource || cmdHasFile
	}

	allCmdsData := cliAllCommandsTmplData{
		ModuleVersion:    opts.ModuleVersion,
		Binary:           binary,
		BinaryPascal:     binaryPascal,
		LeafCommands:     leafCommands,
		ExitCodes:        exitCodes,
		ExitCodeVals:     exitCodeVals,
		GlobalFlags:      globalFlags,
		SpecGlobalFlags:  specGlobalFlagEntries(doc, newSpecFlagEntry),
		ConfigJSON:       configJSON,
		ConfigTOML:       configTOML,
		ConfigYAML:       configYAML,
		HasFileAltSource: hasFileAltSource,
		HasAltSources:    hasAltSources,
		HasShortAliases:  hasExtraShorts(globalFlags),
	}
	allCmdsData.HasRequiredFlags = anyMustBeGiven(globalFlags)
	allCmdsData.HasValueHelpers = anyChoiceLits(globalFlags, func(f cobraFlagEntry) []string { return f.ChoiceLits })
	for i := range cmdFiles {
		allCmdsData.HasRequiredFlags = allCmdsData.HasRequiredFlags || anyMustBeGiven(cmdFiles[i].CobraFlags)
		allCmdsData.HasShortAliases = allCmdsData.HasShortAliases || hasExtraShorts(cmdFiles[i].CobraFlags)
		for _, arg := range cmdFiles[i].CobraArgs {
			allCmdsData.HasValueHelpers = allCmdsData.HasValueHelpers || arg.ParseFn != ""
		}
		allCmdsData.HasValueHelpers = allCmdsData.HasValueHelpers || anyChoiceLits(cmdFiles[i].CobraFlags, func(f cobraFlagEntry) []string { return f.ChoiceLits })
	}

	funcMap := cobraTemplateFuncMap()

	type gencliFile struct {
		outPath  string
		tmplPath string
	}
	gencliFiles := []gencliFile{
		{"gencli/actions.gen.go", "templates/code/cobra/gencli/actions.tmpl"},
		// Only emitted when at least one flag declares alternative sources, so that
		// specs without this feature produce no extra files or imports.
	}
	if hasAltSources {
		gencliFiles = append(gencliFiles, gencliFile{"gencli/config.gen.go", "templates/code/cobra/gencli/config.tmpl"})
	}
	// Only emitted when a positional argument is an integer, number or boolean, or such a flag has choices.
	if allCmdsData.HasValueHelpers {
		gencliFiles = append(gencliFiles, gencliFile{"gencli/values.gen.go", "templates/code/cobra/gencli/values.tmpl"})
	}
	gencliFiles = append(gencliFiles, []gencliFile{
		{"gencli/errors.gen.go", "templates/code/cobra/gencli/errors.tmpl"},
		{"gencli/help.gen.go", "templates/code/cobra/gencli/help.tmpl"},
		{"gencli/iostreams.gen.go", "templates/code/cobra/gencli/iostreams.tmpl"},
		{"gencli/params.gen.go", "templates/code/cobra/gencli/params.tmpl"},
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

	runContent, err := renderCobraTemplate("templates/code/cobra/gencli/run.tmpl", funcMap, allCmdsData)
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
		content, err := renderCobraTemplate("templates/code/cobra/gencli/command.tmpl", funcMap, cmdFile)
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
	doc *spec.Document,
	cmd *spec.CommandItem,
	binary, binaryPascal string,
	moduleVersion string,
	parentSegments []string,
	leafCommands *[]cliCmdEntry,
	cmdFiles *[]cobraCommandFileTmplData,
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
	var cobraArgs []cobraArgEntry
	var cobraFlags []cobraFlagEntry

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
		cobraArgs = append(cobraArgs, cobraArgEntry{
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
		shorthand, extraShorts, extraAliases := cobraSplitAliases(flag.Aliases)
		specFlags = append(specFlags, newSpecFlagEntry(flag))
		cobraFlags = append(cobraFlags, cobraFlagEntry{
			FieldName:    toPascalCase(flag.Name),
			VarName:      "flag" + toPascalCase(flag.Name),
			FlagName:     flag.Name,
			GoType:       toGoType(flag.Type, flag.Variadic),
			CobraBindFn:  cobraBindFn(flag.Type, flag.Variadic),
			Default:      cobraDefaultVal(flag.Default, flag.Type, flag.Variadic),
			Summary:      flag.Summary,
			TypeName:     flagTypeName,
			IsVariadic:   flag.Variadic,
			ChoiceLits:   goFlagChoiceLits(flag),
			Shorthand:    shorthand,
			ExtraShorts:  extraShorts,
			ExtraAliases: extraAliases,
			AltSources:   flag.AltSources,
			IsCount:      flag.IsCount(),
			MustBeGiven:  flag.Required && flag.Default == nil,
		})
	}

	childImports := buildChildImports(cmd.Commands, segments)
	cmdCore.FuncName = commandFuncName(segments)
	cmdCore.SpecFuncName = getSpecFuncName(segments)
	cmdCore.OutPath = commandOutPath(segments)
	cmdCore.CommandLine = strings.Join(segments, " ")
	cmdCore.SpecArgs = specArgs
	cmdCore.SpecFlags = specFlags

	cmdFile := cobraCommandFileTmplData{
		commandFileCoreTmplData:  cmdCore,
		PackageName:              "gencli",
		ChildImports:             childImports,
		CobraArgs:                cobraArgs,
		HasPassthroughArg:        hasPassthroughArg,
		HasPositionalArg:         hasPositionalArg,
		MaxPositional:            maxPositional,
		HasVariadicPositional:    hasVariadicPositional,
		HasRequiredPositionalArg: hasRequiredPositionalArg,
		CobraFlags:               cobraFlags,
	}
	*cmdFiles = append(*cmdFiles, cmdFile)

	for _, subcmd := range cmd.Commands {
		walkCmdTree(doc, subcmd, binary, binaryPascal, moduleVersion, segments, leafCommands, cmdFiles)
	}
}

// buildChildImports returns same-package call stubs for each direct child command.
func buildChildImports(cmds []*spec.CommandItem, parentSegments []string) []subCmdImport {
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

func renderCobraTemplate(tmplPath string, funcMap template.FuncMap, data any) ([]byte, error) {
	content, err := cobraTemplateFiles.ReadFile(tmplPath)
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

// cobraSplitAliases partitions a flag's aliases for cobra/pflag, which supports exactly one
// single-character shorthand per flag. The first short alias becomes the shorthand; any further short
// aliases are returned separately (bound as hidden flags sharing the flag's value); long aliases are
// mapped onto the flag with a normalize function.
func cobraSplitAliases(aliases []string) (shorthand string, extraShorts, longs []string) {
	shorts, longs := splitFlagAliases(aliases)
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
		"hasDefault":       hasDefault,
		"goDefaultLiteral": goDefaultLiteral,
		"specFlagDefault":  func(e specFlagEntry) string { return cobraDefaultVal(e.Default, e.Type, e.Variadic) },
		"hasExtraShorts":   hasExtraShorts,
		"hasExtraAliases": func(flags []cobraFlagEntry) bool {
			for _, f := range flags {
				if len(f.ExtraAliases) > 0 {
					return true
				}
			}
			return false
		},
		"altSources":       formatAltSources,
		"specAltSources":   formatSpecAltSources,
		"requiredFlagHint": requiredFlagHint,
		"anyMustBeGiven":   func(a, b []cobraFlagEntry) bool { return anyMustBeGiven(a) || anyMustBeGiven(b) },
		"altKind":          goAltKind,
		"isSliceType":      func(goType string) bool { return strings.HasPrefix(goType, "[]") },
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
			expr := fmt.Sprintf("%s(c.Flags(), %q, %s)", resolver, f.FlagName, formatAltSources(f.AltSources))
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

// scanCobraAltSources reports whether any flag in the slice declares an alternative
// source (hasAlt), and specifically whether any of them is a $FILE source
// (hasFile). A $FILE source requires the generated config code to import a JSONPath library.
func scanCobraAltSources(flags []cobraFlagEntry) (hasAlt, hasFile bool) {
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

// commandFuncName returns the NewCmd* function name for the given segment path.
// [] -> "NewCmdRoot", ["pet"] -> "NewCmdPet", ["pet","add"] -> "NewCmdPetAdd"
func commandFuncName(segments []string) string {
	if len(segments) == 0 {
		return "NewCmdRoot"
	}
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = toPascalCase(s)
	}
	return "NewCmd" + strings.Join(parts, "")
}

// getSpecFuncName returns the getSpec*Cmd function name for the given segment path.
// [] -> "getSpecRootCmd", ["pet","add"] -> "getSpecPetAddCmd"
func getSpecFuncName(segments []string) string {
	if len(segments) == 0 {
		return "getSpecRootCmd"
	}
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = toPascalCase(s)
	}
	return "getSpec" + strings.Join(parts, "") + "Cmd"
}

// commandOutPath returns the output file path (under gencli/) for the given segment path.
// [] -> "gencli/root.go", ["pet"] -> "gencli/pet.go", ["pet","add"] -> "gencli/pet_add.go"
func commandOutPath(segments []string) string {
	if len(segments) == 0 {
		return "gencli/cmd_root.gen.go"
	}
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = toGoPackageName(s)
	}
	return "gencli/cmd_" + strings.Join(parts, "_") + ".gen.go"
}

// anyMustBeGiven reports whether any flag is required with no default.
func anyMustBeGiven(flags []cobraFlagEntry) bool {
	for _, f := range flags {
		if f.MustBeGiven {
			return true
		}
	}
	return false
}
