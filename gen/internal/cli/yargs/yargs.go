// Package yargs generates a TypeScript CLI for the yargs framework.
package yargs

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"github.com/bcdxn/opencli/gen/internal/cli/codegen"
	"github.com/bcdxn/opencli/gen/internal/cli/gocommon"
	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// yargsAllCmdsTmplData is the top-level data passed to support-file templates (actions, run, etc.).
type yargsAllCmdsTmplData struct {
	ModuleVersion string
	Binary        string
	BinaryPascal  string
	LeafCommands  []yargsCmdEntry
	RootImport    yargsChildImport   // import stub for the root command (used by run.ts)
	ChildImports  []yargsChildImport // direct children of root (used by run.ts)
	ExitCodes     []spec.ExitCode
	ExitCodeVals  codegen.ExitCodeValues
	GlobalFlags   []yargsFlagEntry
	// SpecGlobalFlags are the global flags that help documents.
	SpecGlobalFlags []codegen.SpecFlagEntry
	// Config file paths from global.config (only formats that are declared)
	ConfigJSON string
	ConfigTOML string
	ConfigYAML string
	// HasAltSources is true if any flag declares an alternative source, which
	// requires emitting gencli/config.ts and calling loadConfig at startup.
	HasAltSources bool
	// HasFileAltSource is true if any flag declares a $FILE alternative source,
	// which requires the generated config code to import a JSONPath library.
	HasFileAltSource bool
	// Strict rejects unknown flags and subcommands and non-numeric number values (GenCLIWithStrict).
	Strict bool
	// UsesNumberCoerce is true when some flag in the CLI is checked with numberCoerce, so run() has
	// to clear problems left by an earlier parse.
	UsesNumberCoerce bool
}

// yargsCmdEntry holds pre-computed data for a single leaf command (used by actions/params).
type yargsCmdEntry struct {
	MethodName    string
	ArgsTypeName  string
	FlagsTypeName string
	Args          []yargsFieldEntry
	Flags         []yargsFieldEntry
}

// yargsFieldEntry describes one arg or flag field in a TypeScript interface.
type yargsFieldEntry struct {
	FieldName  string
	TSType     string
	TypeName   string // non-empty when a dedicated enum type is emitted
	Choices    []yargsChoiceEntry
	IsVariadic bool
	IsRequired bool
	// IsList is true for variadic and passthrough arguments, which always resolve to an array
	// (empty when no values were supplied) rather than to `T | undefined`.
	IsList bool
	// IsPassthrough marks an argument collected after `--`.
	IsPassthrough bool
	Default       any
	AltSources    []spec.AlternativeSource // alt-sourced flags may resolve to undefined even when required
}

// yargsChoiceEntry holds one allowed value for an enum field.
type yargsChoiceEntry struct {
	EnumKey string // e.g. AVAILABLE
	Value   string // e.g. "available"
	Literal string // the TypeScript literal of the choice: "available", 3, 0.5 or true
}

// yargsCommandFileTmplData is the template data for a single generated command module file.
type yargsCommandFileTmplData struct {
	codegen.CommandFileCoreTmplData
	SegmentDSL     string
	CommandArgName string // camelCase local variable for yargs argv type annotation
	ChildImports   []yargsChildImport
	YargsArgs      []yargsArgEntry
	YargsFlags     []yargsFlagEntry
	// HasPassthroughArg is true when the command declares an argument collected after `--`; the
	// command's parser is then configured to expose those values untouched.
	HasPassthroughArg bool
	// MaxPositional / HasVariadicPositional: see the Go frameworks. CommandDepth is how many words
	// of argv._ are the command path.
	MaxPositional         int
	HasVariadicPositional bool
	CommandDepth          int
	GlobalFlags           []yargsFlagEntry // non-help/version global flags, shared by all leaf commands
	Strict                bool             // reject unknown subcommands and non-numeric number values (GenCLIWithStrict)
	UsesNumberCoerce      bool             // the command's own or a global flag is checked with numberCoerce; its handler raises the problem
	ConfigImports         []string         // unique resolver names from gencli/config.ts used by this command's alt-source flags
}

// yargsChildImport holds data for importing and registering a child command module.
type yargsChildImport struct {
	FuncName string // e.g. newPetstorePetCmd
	FileName string // e.g. cmd-petstore-pet.gen  (no `.ts` extension, for import path)
	Segment  string
	Summary  string
}

// yargsArgEntry describes how to bind a positional argument in a yargs command.
type yargsArgEntry struct {
	FieldName  string // camelCase field name used in argv (yargs camelises kebab names)
	RawName    string // unmodified name from spec, used for .positional() and the local argv interface
	TSType     string // scalar TypeScript type, used for the .positional() `type`
	IfaceType  string // type of the field in the command's local argv interface (an array for lists)
	IsRequired bool
	IsVariadic bool // collects every remaining positional value into an array
	// MinItems / MaxItems bound the values of a variadic argument when it is given (0: no bound).
	MinItems  int
	MaxItems  int
	IsInteger bool // the spec type is integer: TSType is number, but a fractional value is invalid
	// IsPassthrough marks an argument collected after the POSIX `--` terminator. It is not part of
	// the positional grammar; its values are read from argv["--"] as an array of strings.
	IsPassthrough bool
	TypeName      string // non-empty when the field uses a generated enum type
	Choices       []yargsChoiceEntry
	Default       string //Typescript literal or empty
}

// yargsFlagEntry describes how to bind an option/flag in a yargs command.
type yargsFlagEntry struct {
	FieldName      string // camelCase field on argv
	RawName        string // unmodified name from spec, used for .option() and the local argv interface
	TSType         string
	IsRequired     bool
	IsVariadic     bool
	MinItems       int // bounds on the values of a variadic flag (0: no bound)
	MaxItems       int
	TypeName       string // non-empty when field uses generated enum type
	Choices        []yargsChoiceEntry
	Shorthand      string
	ExtraAliases   []string
	Default        string // TypeScript literal or empty
	Summary        string // flag summary (used for global option registration)
	VariadicCoerce string // pre-rendered JS arrow coercing array elements for non-string variadics ("" otherwise)
	NumberCoerce   string // pre-rendered numberCoerce(...) call rejecting non-numeric values of a scalar number/integer flag
	IsInteger      bool   // the spec type is integer: TSType is number, but a fractional value is invalid
	AltSources     []spec.AlternativeSource
	IsCount        bool // `count` flag: registered with yargs' native counting (`-vvv` => 3)
}

//go:embed templates
var yargsTemplateFiles embed.FS

func Generate(doc *spec.Document, opts *codegen.Options) (map[string][]byte, error) {
	exitCodes, exitCodeVals, err := codegen.ResolveExitCodes(doc)
	if err != nil {
		return nil, err
	}

	out := make(map[string][]byte)

	binary := doc.Info.Binary
	binaryPascal := naming.ToPascalCase(binary)

	var leafCommands []yargsCmdEntry
	var cmdFiles []yargsCommandFileTmplData

	rootCmd := doc.Commands
	walkYargsCmdTree(doc, rootCmd, binary, binaryPascal, opts.ModuleVersion, []string{}, &leafCommands, &cmdFiles)

	if rootCmd.Summary == "" && len(cmdFiles) > 0 {
		cmdFiles[0].Summary = doc.Info.Summary
	}
	if rootCmd.Description == "" && len(cmdFiles) > 0 {
		cmdFiles[0].Description = doc.Info.Description
	}

	rootChildImports := yargsBuildChildImports(rootCmd.Commands, []string{binary})

	var globalFlags []yargsFlagEntry
	configJSON, configTOML, configYAML := "", "", ""
	if doc.Global != nil {
		configJSON = doc.Global.Config.JSON
		configTOML = doc.Global.Config.TOML
		configYAML = doc.Global.Config.YAML
		for _, flag := range doc.Global.Flags {
			if flag.Name == "help" || flag.Name == "version" {
				continue
			}
			shorthand, extraAliases := naming.SplitAliases(flag.Aliases)

			// Choice-constrained globals get the same enum metadata as command flags so
			// that root options emit .choices(...) and alt-sourced values are validated
			// with assertChoice. The TSType stays the base type (not the enum name): it is
			// used for resolver lookup in resolveFlagValue, which keys on "string"/"number".
			flagTypeName := ""
			var choices []yargsChoiceEntry
			if len(flag.Choices) > 0 {
				// Every type's choices are registered with yargs and checked on alternative-source
				// values; only a string flag also gets a generated enum.
				choices = yargsChoiceEntries(flag.Choices, flag.Type)
				if flag.Type == "string" || flag.Type == "" {
					flagTypeName = binaryPascal + naming.ToPascalCase(flag.Name)
				}
			}

			globalFlags = append(globalFlags, yargsFlagEntry{
				FieldName:      naming.ToCamelCase(flag.Name),
				RawName:        flag.Name,
				TSType:         toTSType(flag.Type, flag.Variadic),
				IsRequired:     flag.Required,
				IsVariadic:     flag.Variadic,
				MinItems:       gocommon.FlagBound(flag, flag.MinItems),
				MaxItems:       gocommon.FlagBound(flag, flag.MaxItems),
				VariadicCoerce: yargsVariadicCoerce(flag.Type, flag.Name),
				NumberCoerce:   yargsNumberCoerce(flag),
				IsInteger:      flag.Type == "integer",
				TypeName:       flagTypeName,
				Choices:        choices,
				Shorthand:      shorthand,
				ExtraAliases:   extraAliases,
				Default:        yargsFlagDefault(flag.Default, flag.Variadic),
				Summary:        flag.Summary,
				AltSources:     flag.AltSources,
				IsCount:        flag.IsCount(),
			})
		}
	}

	// Track alternative-source usage across all flags so we know whether to emit
	// gencli/config.ts (and call loadConfig from run.tmpl). A $FILE source
	// additionally requires the generated config code to import a JSONPath library.
	hasAltSources, hasFileAltSource := scanYargsAltSources(globalFlags)
	for i := range cmdFiles {
		cmdHasAlt, cmdHasFile := scanYargsAltSources(cmdFiles[i].YargsFlags)
		hasAltSources = hasAltSources || cmdHasAlt
		hasFileAltSource = hasFileAltSource || cmdHasFile
	}

	// Without strict mode yargs keeps its lenient parsing: number flags are coerced to numbers without
	// being checked, as they were before the numeric check existed.
	for i := range cmdFiles {
		cmdFiles[i].Strict = opts.Strict
		if !opts.Strict {
			relaxYargsNumberFlags(cmdFiles[i].YargsFlags)
		}
	}
	if !opts.Strict {
		relaxYargsNumberFlags(globalFlags)
	}
	for i := range cmdFiles {
		cmdFiles[i].UsesNumberCoerce = usesNumberCoerce(cmdFiles[i].YargsFlags) || usesNumberCoerce(globalFlags)
	}

	allCmdsData := yargsAllCmdsTmplData{
		Strict:           opts.Strict,
		UsesNumberCoerce: anyNumberCoerce(globalFlags, cmdFiles),
		ModuleVersion:    opts.ModuleVersion,
		Binary:           binary,
		BinaryPascal:     binaryPascal,
		LeafCommands:     leafCommands,
		ChildImports:     rootChildImports,
		ExitCodes:        exitCodes,
		ExitCodeVals:     exitCodeVals,
		GlobalFlags:      globalFlags,
		SpecGlobalFlags:  codegen.SpecGlobalFlagEntries(doc, codegen.NewSpecFlagEntry),
		ConfigJSON:       configJSON,
		ConfigTOML:       configTOML,
		ConfigYAML:       configYAML,
		HasAltSources:    hasAltSources,
		HasFileAltSource: hasFileAltSource,
		RootImport: yargsChildImport{
			FuncName: yargsCommandFuncName([]string{binary}),
			FileName: yargsCommandFileName([]string{binary}),
			Segment:  binary,
			Summary:  doc.Info.Summary,
		},
	}
	funcMap := yargsTemplateFuncMap()

	type gencliFile struct {
		outPath  string
		tmplPath string
	}
	supportFiles := []gencliFile{
		{"gencli/actions.gen.ts", "templates/gencli/actions.tmpl"},
		// Only emitted when at least one flag declares alternative sources, so that
		// specs without this feature produce no extra files or imports.
	}
	if hasAltSources {
		supportFiles = append(supportFiles, gencliFile{"gencli/config.gen.ts", "templates/gencli/config.tmpl"})
	}
	supportFiles = append(supportFiles,
		gencliFile{"gencli/params.gen.ts", "templates/gencli/params.tmpl"},
		gencliFile{"gencli/errors.gen.ts", "templates/gencli/errors.tmpl"},
		gencliFile{"gencli/help.gen.ts", "templates/gencli/help.tmpl"},
		gencliFile{"gencli/types.gen.ts", "templates/gencli/types.tmpl"},
		gencliFile{"gencli/run.gen.ts", "templates/gencli/run.tmpl"},
	)
	for _, f := range supportFiles {
		content, err := renderYargsTemplate(f.tmplPath, funcMap, allCmdsData)
		if err != nil {
			return nil, fmt.Errorf("rendering %s: %w", f.outPath, err)
		}
		out[f.outPath] = content
	}

	sort.Slice(cmdFiles, func(i, j int) bool { return cmdFiles[i].OutPath < cmdFiles[j].OutPath })
	for i := range cmdFiles {
		cmdFiles[i].GlobalFlags = globalFlags
	}
	// Collect the resolver functions each command file needs from gencli/config.ts,
	// based on its own flags plus any alt-source global flags (which every leaf
	// command handler also resolves).
	hasGlobalAlt, _ := scanYargsAltSources(globalFlags)
	for i := range cmdFiles {
		seen := make(map[string]bool)
		var imports []string
		addResolver := func(f yargsFlagEntry) {
			if len(f.AltSources) == 0 {
				return
			}
			// Choice-typed alt-source flags also need assertChoice to validate values
			// resolved from $ENV/$FILE against the declared choices.
			if len(f.Choices) > 0 && !seen["assertChoice"] {
				seen["assertChoice"] = true
				imports = append(imports, "assertChoice")
			}
			if !f.IsCount && !seen["checkAltSource"] {
				seen["checkAltSource"] = true
				imports = append(imports, "checkAltSource")
			}
			if r, ok := yargsAltSourceResolvers[f.TSType]; ok && !seen[r] {
				seen[r] = true
				imports = append(imports, r)
			}
		}
		for _, f := range cmdFiles[i].YargsFlags {
			addResolver(f)
		}
		if hasGlobalAlt {
			for _, f := range globalFlags {
				addResolver(f)
			}
		}
		cmdFiles[i].ConfigImports = imports
	}
	for _, cmdFile := range cmdFiles {
		content, err := renderYargsTemplate("templates/gencli/command.tmpl", funcMap, cmdFile)
		if err != nil {
			return nil, fmt.Errorf("rendering %s: %w", cmdFile.OutPath, err)
		}
		out[cmdFile.OutPath] = content
	}

	return out, nil
}

// walkYargsCmdTree recursively collects template data for all commands in the tree.
func walkYargsCmdTree(
	doc *spec.Document,
	cmd *spec.CommandItem,
	binary, binaryPascal string,
	moduleVersion string,
	parentSegments []string,
	leafCommands *[]yargsCmdEntry,
	cmdFiles *[]yargsCommandFileTmplData,
) {
	segments := codegen.AppendSegment(parentSegments, cmd.Segment)

	isGroup := cmd.Kind == spec.CommandKindGroup || len(cmd.Commands) > 0
	cmdCore := codegen.BuildCommandFileCore(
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
		entry := yargsCmdEntry{
			MethodName:    methodName,
			ArgsTypeName:  methodName + "Args",
			FlagsTypeName: methodName + "Flags",
		}
		for _, arg := range cmd.Args {
			fe := yargsFieldEntry{
				FieldName:  naming.ToCamelCase(arg.Name),
				TSType:     yargsArgFieldType(arg),
				IsRequired: arg.Required,
				IsVariadic: arg.Variadic && !arg.Passthrough,
				IsList:     arg.Variadic || arg.Passthrough,
				// passthrough arguments are read from argv["--"], never from the positional grammar
				IsPassthrough: arg.Passthrough,
				Default:       arg.Default,
			}
			if yargsArgIsEnum(arg) {
				fe.TypeName = methodName + naming.ToPascalCase(arg.Name)
				fe.TSType = fe.TypeName
				if arg.Variadic {
					fe.TSType += "[]"
				}
				fe.Choices = yargsChoiceEntries(arg.Choices, arg.Type)
			}
			entry.Args = append(entry.Args, fe)
		}
		for _, flag := range cmd.Flags {
			fe := yargsFieldEntry{
				FieldName:  naming.ToCamelCase(flag.Name),
				TSType:     toTSType(flag.Type, flag.Variadic),
				IsRequired: flag.Required,
				IsVariadic: flag.Variadic,
				Default:    flag.Default,
				AltSources: flag.AltSources,
			}
			if len(flag.Choices) > 0 && (flag.Type == "string" || flag.Type == "") {
				fe.TypeName = methodName + naming.ToPascalCase(flag.Name)
				fe.TSType = fe.TypeName
				if flag.Variadic {
					fe.TSType += "[]"
				}
				fe.Choices = yargsChoiceEntries(flag.Choices, flag.Type)
			}
			entry.Flags = append(entry.Flags, fe)
		}
		*leafCommands = append(*leafCommands, entry)
	}

	var yargsArgs []yargsArgEntry
	hasPassthroughArg := false
	maxPositional, hasVariadicPositional := 0, false
	var yargsFlags []yargsFlagEntry
	var specArgs []codegen.SpecArgEntry
	var specFlags []codegen.SpecFlagEntry

	for _, arg := range cmd.Args {
		argTypeName := ""
		var choices []yargsChoiceEntry
		if len(arg.Choices) > 0 && !arg.Passthrough {
			// Only a string argument gets a generated enum type; the choices of a number or boolean
			// argument are checked by the handler, which hands the action the number or boolean.
			if yargsArgIsEnum(arg) {
				argTypeName = methodName + naming.ToPascalCase(arg.Name)
			}
			choices = yargsChoiceEntries(arg.Choices, arg.Type)
		}
		specArgs = append(specArgs, codegen.SpecArgEntry{Name: arg.Name, Summary: arg.Summary, Default: codegen.SpecArgDefault(arg)})
		scalarType := toTSType(arg.Type, false)
		yargsArgs = append(yargsArgs, yargsArgEntry{
			FieldName:     naming.ToCamelCase(arg.Name),
			RawName:       arg.Name,
			TSType:        scalarType,
			IfaceType:     yargsArgFieldType(arg),
			IsInteger:     arg.Type == "integer",
			IsRequired:    arg.Required,
			IsVariadic:    arg.Variadic && !arg.Passthrough,
			MinItems:      variadicBound(arg, arg.MinItems),
			MaxItems:      variadicBound(arg, arg.MaxItems),
			IsPassthrough: arg.Passthrough,
			TypeName:      argTypeName,
			Choices:       choices,
			Default:       yargsArgDefaultLit(arg),
		})
		hasPassthroughArg = hasPassthroughArg || arg.Passthrough
		if !arg.Passthrough {
			maxPositional++
			hasVariadicPositional = hasVariadicPositional || arg.Variadic
		}
	}

	for _, flag := range cmd.Flags {
		flagTypeName := ""
		var choices []yargsChoiceEntry
		if len(flag.Choices) > 0 {
			choices = yargsChoiceEntries(flag.Choices, flag.Type)
			if flag.Type == "string" || flag.Type == "" {
				flagTypeName = methodName + naming.ToPascalCase(flag.Name)
			}
		}
		shorthand := ""
		extraAliases := []string{}
		for _, a := range flag.Aliases {
			if len(a) == 1 && shorthand == "" {
				shorthand = a
			}
			extraAliases = append(extraAliases, a)
		}
		specFlags = append(specFlags, codegen.NewSpecFlagEntry(flag))
		yargsFlags = append(yargsFlags, yargsFlagEntry{
			FieldName:      naming.ToCamelCase(flag.Name),
			RawName:        flag.Name,
			TSType:         toTSType(flag.Type, flag.Variadic),
			IsRequired:     flag.Required,
			IsVariadic:     flag.Variadic,
			MinItems:       gocommon.FlagBound(flag, flag.MinItems),
			MaxItems:       gocommon.FlagBound(flag, flag.MaxItems),
			VariadicCoerce: yargsVariadicCoerce(flag.Type, flag.Name),
			NumberCoerce:   yargsNumberCoerce(flag),
			IsInteger:      flag.Type == "integer",
			TypeName:       flagTypeName,
			Choices:        choices,
			Shorthand:      shorthand,
			ExtraAliases:   extraAliases,
			Default:        yargsFlagDefault(flag.Default, flag.Variadic),
			AltSources:     flag.AltSources,
			IsCount:        flag.IsCount(),
		})
	}

	childImports := yargsBuildChildImports(cmd.Commands, segments)
	cmdCore.FuncName = yargsCommandFuncName(segments)
	cmdCore.SpecFuncName = yargsSpecFuncName(segments)
	cmdCore.OutPath = yargsCommandOutPath(segments)
	cmdCore.CommandLine = strings.Join(segments, " ")
	cmdCore.SpecArgs = specArgs
	cmdCore.SpecFlags = specFlags

	cmdFile := yargsCommandFileTmplData{
		CommandFileCoreTmplData: cmdCore,
		SegmentDSL:              yargsCommandDSL(cmd),
		CommandArgName:          naming.ToCamelCase(strings.Join(segments, "-")) + "Args",
		ChildImports:            childImports,
		YargsArgs:               yargsArgs,
		HasPassthroughArg:       hasPassthroughArg,
		MaxPositional:           maxPositional,
		HasVariadicPositional:   hasVariadicPositional,
		CommandDepth:            len(segments) - 1,
		YargsFlags:              yargsFlags,
	}
	*cmdFiles = append(*cmdFiles, cmdFile)

	for _, subcmd := range cmd.Commands {
		walkYargsCmdTree(doc, subcmd, binary, binaryPascal, moduleVersion, segments, leafCommands, cmdFiles)
	}
}

func yargsBuildChildImports(cmds []*spec.CommandItem, parentSegments []string) []yargsChildImport {
	var imports []yargsChildImport
	for _, cmd := range cmds {
		childSegs := make([]string, len(parentSegments)+1)
		copy(childSegs, parentSegments)
		childSegs[len(parentSegments)] = cmd.Segment
		imports = append(imports, yargsChildImport{
			FuncName: yargsCommandFuncName(childSegs),
			FileName: yargsCommandFileName(childSegs),
			Segment:  cmd.Segment,
			Summary:  cmd.Summary,
		})
	}
	return imports
}

func renderYargsTemplate(tmplPath string, funcMap template.FuncMap, data any) ([]byte, error) {
	content, err := yargsTemplateFiles.ReadFile(tmplPath)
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

// helpDefaultText renders a flag's default value the way generated help shows it, e.g.:
// (default "rex") for a string and (default 3) for a number, or an empty string if there is none.
func helpDefaultText(def any) string {
	if def == nil {
		return ""
	}
	if s, ok := def.(string); ok {
		return fmt.Sprintf("(default %q)", s)
	}
	return fmt.Sprintf("(default %v)", def)
}

// yargsArgDefaultLit returns the TypeScript literal for a positional argument's default, used when it
// is not given on the command line, or "" if it has none that applies. The codec coerces defaults to
// string, int64, float64 or bool, but a document handed straight to the generator need not have been
// through the codec, so every Go integer and float kind is accepted.
func yargsArgDefaultLit(arg spec.ArgumentItem) string {
	if !codegen.ArgDefaultApplies(arg) {
		return ""
	}
	v := reflect.ValueOf(arg.Default)
	switch v.Kind() {
	case reflect.String:
		lit, _ := json.Marshal(v.String())
		return string(lit)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		switch {
		case math.IsNaN(f):
			return "NaN"
		case math.IsInf(f, 1):
			return "Infinity"
		case math.IsInf(f, -1):
			return "-Infinity"
		}
		return strconv.FormatFloat(f, 'f', -1, v.Type().Bits())
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	}
	return ""
}

// helpFlagType returns the flag's type as the spec names it (string, number, integer, boolean or
// count), which is what generated help displays in every framework.
func helpFlagType(t string) string {
	if t == "" {
		return "string"
	}
	return t
}

func yargsTemplateFuncMap() template.FuncMap {
	return template.FuncMap{
		"hasDefault":      codegen.HasDefault,
		"helpDefaultText": helpDefaultText,
		"specFlagNotes":   codegen.SpecFlagNotes,
		// tsHelpType is the flag type shown in generated help.
		"tsHelpType": helpFlagType,
		"tsString": func(s string) string {
			return fmt.Sprintf("%q", s)
		},
		// collectParamImports returns the unique param type names (ArgsTypeName /
		// FlagsTypeName) that are actually needed by at least one leaf command.
		"collectParamImports": func(cmds []yargsCmdEntry) []string {
			seen := make(map[string]bool)
			var result []string
			for _, cmd := range cmds {
				if len(cmd.Args) > 0 && !seen[cmd.ArgsTypeName] {
					seen[cmd.ArgsTypeName] = true
					result = append(result, cmd.ArgsTypeName)
				}
				if len(cmd.Flags) > 0 && !seen[cmd.FlagsTypeName] {
					seen[cmd.FlagsTypeName] = true
					result = append(result, cmd.FlagsTypeName)
				}
			}
			return result
		},
		"joinStrings": strings.Join,
		// requiredAltFlags returns only the flags that are both required and declare an
		// alternative source. Such flags skip demandOption (a CLI-absent value may still
		// resolve from env/config), so the handler must validate after resolution that at
		// least one source produced a value before calling the action.
		// boundedFlags returns the variadic flags with a bounds check to generate.
		"boundedFlags": func(flags []yargsFlagEntry) []yargsFlagEntry {
			var result []yargsFlagEntry
			for _, f := range flags {
				if f.IsVariadic && gocommon.HasBounds(f.MinItems, f.MaxItems) {
					result = append(result, f)
				}
			}
			return result
		},
		"requiredAltFlags": func(flags []yargsFlagEntry) []yargsFlagEntry {
			var result []yargsFlagEntry
			for _, f := range flags {
				if f.IsRequired && len(f.AltSources) > 0 {
					result = append(result, f)
				}
			}
			return result
		},
		// resolveFlagValue returns the expression that yields a flag's value in
		// generated command code. Without alternative sources it reads the parsed
		// argv field directly; with alt-sources it calls the type-specific resolver
		// from gencli/config.ts, which prefers an explicit CLI value and otherwise
		// falls back to env/config in declared order. For choice-typed flags the
		// resolved expression is additionally wrapped in assertChoice: yargs only
		// validates values parsed from the command line against .choices(), so a
		// value sourced from $ENV or $FILE must be checked here before it reaches
		// the action — mirroring the IsValid() check the Go generators perform.
		"usesNumberCoerce": usesNumberCoerce,
		"altNames":         func(f yargsFlagEntry) string { return formatTSAltNames(yargsAltSourceNames(f)) },
		"altSources":       formatTSAltSources,
		// altKind returns the quoted checkAltSource kind for a flag: its TypeScript element type, or
		// "integer" for an integer flag, whose values must be whole numbers.
		"altKind": func(f yargsFlagEntry) string {
			kind := strings.TrimSuffix(f.TSType, "[]")
			if f.IsInteger {
				kind = "integer"
			}
			return fmt.Sprintf("%q", kind)
		},
		"resolveFlagValue": func(f yargsFlagEntry) string {
			if len(f.AltSources) == 0 {
				return plainYargsFlagExpr(f)
			}
			resolver, ok := yargsAltSourceResolvers[f.TSType]
			if !ok {
				return plainYargsFlagExpr(f)
			}
			names := formatTSAltNames(yargsAltSourceNames(f))
			expr := fmt.Sprintf("%s(argv, %s, %s)", resolver, names, formatTSAltSources(f.AltSources))
			if len(f.Choices) > 0 {
				expr = fmt.Sprintf("assertChoice(%q, (%s) as %s | undefined, [%s])", f.RawName, expr, yargsFlagEnumType(f), yargsChoicesLiteral(f.Choices))
			}
			return expr
		},
	}
}

// plainYargsFlagExpr returns the expression for a flag with no alternative sources:
// the parsed argv field cast to its generated type (choices enum when one exists, else
// the base TS type). This mirrors the pre-alt-source template exactly so that specs
// without alternative sources produce byte-identical output.
func plainYargsFlagExpr(f yargsFlagEntry) string {
	if f.TypeName != "" {
		return fmt.Sprintf("argv.%s as %s", f.FieldName, yargsFlagEnumType(f))
	}
	return fmt.Sprintf("argv.%s as %s", f.FieldName, f.TSType)
}

// yargsFlagEnumType is the TypeScript type of a choice-constrained flag's value: its generated enum, or
// an array of it for a variadic flag. A flag without an enum (a number or boolean one) keeps its type.
func yargsFlagEnumType(f yargsFlagEntry) string {
	if f.TypeName == "" {
		return f.TSType
	}
	if f.IsVariadic {
		return f.TypeName + "[]"
	}
	return f.TypeName
}

// yargsChoicesLiteral renders a flag's allowed choices as a TypeScript string array
// literal (e.g. ["text", "json"]) for use in the assertChoice call.
func yargsChoicesLiteral(choices []yargsChoiceEntry) string {
	vals := make([]string, len(choices))
	for i, c := range choices {
		vals[i] = fmt.Sprintf("%q", c.Value)
	}
	return strings.Join(vals, ", ")
}

// scanYargsAltSources reports whether any flag in the slice declares an alternative
// source (hasAlt), and specifically whether any of them is a $FILE source
// (hasFile). A $FILE source requires the generated config code to import a JSONPath library.
func scanYargsAltSources(flags []yargsFlagEntry) (hasAlt, hasFile bool) {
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

// yargsAltSourceResolvers maps a TypeScript flag type to the generated resolver
// function in gencli/config.ts that falls back to alternative sources when the
// flag was not provided on the command line.
var yargsAltSourceResolvers = map[string]string{
	"string":    "resolveStringFlag",
	"number":    "resolveNumberFlag",
	"boolean":   "resolveBoolFlag",
	"string[]":  "resolveStringSliceFlag",
	"number[]":  "resolveNumberSliceFlag",
	"boolean[]": "resolveBoolSliceFlag",
}

// formatTSAltSources formats a slice of spec.AlternativeSource as a TypeScript array
// literal of the generated AltSource type, for use in generated template code.
func formatTSAltSources(sources []spec.AlternativeSource) string {
	if len(sources) == 0 {
		return "[]"
	}
	parts := make([]string, 0, len(sources))
	for _, s := range sources {
		parts = append(parts, fmt.Sprintf("{ type: %q, property: %q }", s.Type, s.Property))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// yargsAltSourceNames returns every option spelling that can reference the flag on the
// command line: its camelCase field name (always first — used to read argv), its raw
// spec name when different (yargs accepts kebab-case too), and all aliases. The generated
// wasSetOnCli scanner matches process.argv tokens against this list, mirroring how pflag's
// Changed and urfave/cli's IsSet account for shorthands and aliases.
func yargsAltSourceNames(f yargsFlagEntry) []string {
	seen := make(map[string]bool)
	var names []string
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			names = append(names, s)
		}
	}
	add(f.FieldName)
	add(f.RawName)
	add(f.Shorthand)
	for _, a := range f.ExtraAliases {
		add(a)
	}
	return names
}

// formatTSAltNames formats the accepted option-name list as a TypeScript string array literal.
func formatTSAltNames(names []string) string {
	parts := make([]string, 0, len(names))
	for _, n := range names {
		parts = append(parts, fmt.Sprintf("%q", n))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// yargsSpecFuncName returns the help-data factory function name for a command.
// ["petstore","pet","add"] -> "getPetstorePetAddCmdHelpData"
func yargsSpecFuncName(segments []string) string {
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = naming.ToPascalCase(s)
	}
	return "get" + strings.Join(parts, "") + "CmdHelpData"
}

// yargsCommandFuncName returns the factory function name for a command (camelCase).
// ["petstore","pet","add"] -> "newPetstorePetAddCmd"
func yargsCommandFuncName(segments []string) string {
	parts := make([]string, len(segments))
	for i, s := range segments {
		parts[i] = naming.ToPascalCase(s)
	}
	return "new" + strings.Join(parts, "") + "Cmd"
}

// yargsCommandFileName returns the module name of a command's generated file: the output file without
// its `.ts` extension, which is also its import path. Like every generated Go file ends in `.gen.go`,
// every generated TypeScript file ends in `.gen.ts`.
// ["petstore","pet","add"] -> "cmd-petstore-pet-add.gen"
func yargsCommandFileName(segments []string) string {
	lower := make([]string, len(segments))
	for i, s := range segments {
		lower[i] = strings.ToLower(s)
	}
	return "cmd-" + strings.Join(lower, "-") + ".gen"
}

// yargsCommandOutPath returns the relative output path for a command module.
// ["petstore","pet","add"] -> "gencli/cmd-petstore-pet-add.gen.ts"
func yargsCommandOutPath(segments []string) string {
	return "gencli/" + yargsCommandFileName(segments) + ".ts"
}

// yargsArgFieldType returns the TypeScript type of a positional argument as the action receives it.
// Variadic arguments are arrays of their element type and passthrough arguments (everything after
// `--`) are always arrays of strings; both are empty arrays when nothing was supplied.
// yargsArgIsEnum reports whether a positional argument is typed as a generated enum: it has choices
// and is a string, like a flag with choices. The values of a number or boolean argument stay numbers
// and booleans, so a string enum would not describe what the action receives.
func yargsArgIsEnum(arg spec.ArgumentItem) bool {
	return len(arg.Choices) > 0 && !arg.Passthrough && (arg.Type == "string" || arg.Type == "")
}

func yargsArgFieldType(arg spec.ArgumentItem) string {
	if arg.Passthrough {
		return "string[]"
	}
	return toTSType(arg.Type, arg.Variadic)
}

// yargsCommandDSL builds the command property for yargs data: the command name and its aliases,
// followed by the positional arguments in yargs' command grammar:
//
//	<name>   required            [name]   optional
//	<name..> required variadic   [name..] optional variadic
//
// The brackets are what make yargs enforce an argument; options such as demandOption are ignored
// for positionals. Passthrough arguments (after `--`) are not part of the grammar.
func yargsCommandDSL(cmd *spec.CommandItem) string {
	aliases := []string{cmd.Segment}
	for _, alias := range cmd.Aliases {
		aliases = append(aliases, alias)
	}

	// Positional arguments are not part of the command string: the generated handler binds them from the
	// tokens that are not options, because yargs registers a positional as an option too (`--id=7`
	// would populate it) and reads the values after `--` too late to bind them.
	return strings.Join(aliases, "|")
}

// numberCoerceCall renders the generated numberCoerce(...) call for a number or integer flag.
func numberCoerceCall(flagType, name string) string {
	return fmt.Sprintf("numberCoerce(%q, %t)", name, flagType == "integer")
}

// yargsNumberCoerce returns the coerce call that rejects non-numeric values of a scalar number or
// integer flag, or "" for every other flag (variadic flags use VariadicCoerce, which does the same).
func yargsNumberCoerce(flag spec.FlagItem) string {
	if flag.Variadic || flag.IsCount() || (flag.Type != "integer" && flag.Type != "number") {
		return ""
	}
	return numberCoerceCall(flag.Type, flag.Name)
}

// relaxYargsNumberFlags drops the numeric validation from number and integer flags, leaving the plain
// coercion yargs needs: scalars use yargs' own number parsing and variadics map their elements.
func relaxYargsNumberFlags(flags []yargsFlagEntry) {
	for i := range flags {
		flags[i].NumberCoerce = ""
		if strings.Contains(flags[i].VariadicCoerce, "numberCoerce(") {
			flags[i].VariadicCoerce = "(v) => Array.isArray(v) ? v.map(Number) : v"
		}
	}
}

// anyNumberCoerce reports whether any global or command flag uses numberCoerce.
func anyNumberCoerce(globalFlags []yargsFlagEntry, cmdFiles []yargsCommandFileTmplData) bool {
	if usesNumberCoerce(globalFlags) {
		return true
	}
	for _, f := range cmdFiles {
		if usesNumberCoerce(f.YargsFlags) {
			return true
		}
	}
	return false
}

// usesNumberCoerce reports whether any flag's generated option needs the numberCoerce helper.
func usesNumberCoerce(flags []yargsFlagEntry) bool {
	for _, f := range flags {
		if strings.Contains(f.VariadicCoerce+f.NumberCoerce, "numberCoerce(") {
			return true
		}
	}
	return false
}

// yargsVariadicCoerce returns a pre-rendered JavaScript arrow function that maps
// the array elements of a non-string variadic flag to their proper JS type, or ""
// when no coercion is needed (non-variadics and string variadics). Yargs has no
// native typed-array support: with only `type: "array"`, elements arrive as
// strings (and the parser's numeric heuristic misses non-integers), so we coerce
// explicitly. The Array.isArray guard keeps absent flags undefined rather than
// turning them into empty arrays.
func yargsVariadicCoerce(t, name string) string {
	switch t {
	case "integer", "number":
		return numberCoerceCall(t, name)
	case "boolean":
		return `(v) => Array.isArray(v) ? v.map((x) => x === true || x === "true") : v`
	default:
		return ""
	}
}

// yargsFlagDefault renders a flag default as a TypeScript literal. A scalar default on a variadic
// flag is wrapped in a one-element array: yargs does not coerce defaults, so a bare string would
// both break the inferred argv type (string | string[]) and reach the action as a string.
func yargsFlagDefault(val any, variadic bool) string {
	if variadic && val != nil {
		switch val.(type) {
		case []string, []int64, []float64, []bool:
		default:
			if lit := yargsDefaultVal(val); lit != "" {
				return "[" + lit + "]"
			}
		}
	}
	return yargsDefaultVal(val)
}

// yargsDefaultVal returns a TypeScript literal default value for a flag. The
// codec normalizes defaults to string/int64/float64/bool (and typed slices for
// variadic flags); the other scalar cases are kept as defensive fallbacks.
func yargsDefaultVal(val any) string {
	switch v := val.(type) {
	case []string:
		parts := make([]string, len(v))
		for i, s := range v {
			parts[i] = fmt.Sprintf("\"%s\"", strings.ReplaceAll(s, "\"", "\\\""))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case []int64:
		parts := make([]string, len(v))
		for i, n := range v {
			parts[i] = strconv.FormatInt(n, 10)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case []float64:
		parts := make([]string, len(v))
		for i, f := range v {
			parts[i] = strconv.FormatFloat(f, 'f', -1, 64)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case []bool:
		parts := make([]string, len(v))
		for i, b := range v {
			parts[i] = strconv.FormatBool(b)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case string:
		return fmt.Sprintf("\"%s\"", strings.ReplaceAll(fmt.Sprintf("%s", val), "\"", "\\\""))
	case int, int32, int64, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		return fmt.Sprintf("%t", val)
	default:
		return ""
	}
}

// yargsChoiceEntries returns the members of a choice list: one per choice, keyed by its canonical
// text in SCREAMING_SNAKE_CASE (used when the choices become an enum) and with its TypeScript literal,
// a quoted string for a string choice and a plain number or boolean otherwise.
func yargsChoiceEntries(choices []spec.Choice, typ string) []yargsChoiceEntry {
	var entries []yargsChoiceEntry
	for _, c := range choices {
		valStr := spec.ScalarString(c.Value)
		lit := strconv.Quote(valStr)
		if typ == "integer" || typ == "number" || typ == "boolean" {
			lit = valStr
		}
		entries = append(entries, yargsChoiceEntry{
			EnumKey: strings.ToUpper(strings.ReplaceAll(naming.ToGoPackageName(valStr), "-", "_")),
			Value:   valStr,
			Literal: lit,
		})
	}
	return entries
}

// variadicBound returns an item bound for a variadic, non-passthrough argument and 0 for any other.
func variadicBound(arg spec.ArgumentItem, n int) int {
	if arg.Variadic && !arg.Passthrough {
		return n
	}
	return 0
}
