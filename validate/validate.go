// Package validate provides validation capabilities for OpenCLI specification documents.
// It performs both JSON Schema validation and logical constraint checking.
package validate

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// ValidationError describes a logical constraint violation detected during
// spec validation, beyond what JSON Schema can express.
//
// Message holds the human-readable description of the problem.
// Path indicates where in the spec the violation occurred, using dot-notation
// keys (e.g. "commands.deploy.arguments"). An empty path means the error is
// global and not tied to a specific node.
type ValidationError struct {
	Message string
	Path    string
}

func (e *ValidationError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s (at %s)", e.Message, e.Path)
	}
	return e.Message
}

// schemaValidationError wraps a *jsonschema.ValidationError to produce clean,
// human-readable output without exposing internal schema file paths.
type schemaValidationError struct {
	causes []*jsonschema.ValidationError
}

var schemaPrinter = message.NewPrinter(language.English)

func (e *schemaValidationError) Error() string {
	var sb strings.Builder
	for i, cause := range e.causes {
		if i > 0 {
			sb.WriteByte('\n')
		}
		writeSchemaError(&sb, cause, 0)
	}
	return sb.String()
}

// writeSchemaError recursively formats a ValidationError, skipping Group
// wrappers that only add noise.
func writeSchemaError(sb *strings.Builder, e *jsonschema.ValidationError, depth int) {
	// Skip group-only wrappers and descend directly into their causes.
	if _, ok := e.ErrorKind.(*kind.Group); ok {
		for i, cause := range e.Causes {
			if depth > 0 || i > 0 {
				sb.WriteByte('\n')
			}
			writeSchemaError(sb, cause, depth)
		}
		return
	}

	if depth > 0 {
		sb.WriteByte('\n')
		for i := 0; i < depth; i++ {
			sb.WriteString("  ")
		}
	}
	sb.WriteString("- ")
	if len(e.InstanceLocation) > 0 {
		fmt.Fprintf(sb, "at '/%s': ", strings.Join(e.InstanceLocation, "/"))
	}
	if _, ok := e.ErrorKind.(*kind.FalseSchema); ok {
		sb.WriteString(falseSchemaMessage(e.InstanceLocation))
	} else {
		sb.WriteString(e.ErrorKind.LocalizedString(schemaPrinter))
	}

	for _, cause := range e.Causes {
		writeSchemaError(sb, cause, depth+1)
	}
}

// falseSchemaMessage explains a property the schema forbids in this context. The schema only uses
// `false` subschemas for conditional rules (e.g.: `minItems` requires `variadic`, and `count` flags
// cannot be variadic or have choices, defaults or alternative sources), where the library's own
// "false schema" wording says nothing useful.
func falseSchemaMessage(location []string) string {
	if len(location) == 0 {
		return "not allowed here"
	}
	property := location[len(location)-1]
	switch property {
	case "minItems", "maxItems":
		return fmt.Sprintf("'%s' is only allowed when 'variadic' is true, and never on a 'count' flag", property)
	case "choices", "default", "alternativeSources":
		return fmt.Sprintf("'%s' is not allowed on a 'count' flag", property)
	}
	return fmt.Sprintf("'%s' is not allowed here", property)
}

// wrapSchemaError converts a *jsonschema.ValidationError into the cleaner
// schemaValidationError type. Other error types are returned unchanged.
func wrapSchemaError(err error) error {
	verr, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return err
	}
	return &schemaValidationError{causes: verr.Causes}
}

//go:generate cp ../spec.schema.json ./spec.schema.json
//go:embed spec.schema.json
var schemaBytes []byte

var (
	compilerOnce sync.Once
	compilerErr  error
	schema       *jsonschema.Schema
)

func ensureCompiler() error {
	compilerOnce.Do(func() {
		schema, compilerErr = compileSchema(schemaBytes, "spec.schema.json")
	})
	return compilerErr
}

// compileSchema compiles the JSON Schema in contents, registering it under the resource name url.
func compileSchema(contents []byte, url string) (*jsonschema.Schema, error) {
	schemaContents, err := jsonschema.UnmarshalJSON(bytes.NewReader(contents))
	if err != nil {
		return nil, err
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource(url, schemaContents); err != nil {
		return nil, err
	}
	return c.Compile(url)
}

// ValidateJSON validates a JSON-encoded OpenCLI spec document against the
// JSON Schema and applies additional logical checks.
//
// For example:
//
//	data, _ := os.ReadFile("my-cli.ocs.json")
//	if err := validate.ValidateJSON(data); err != nil {
//	    log.Fatal(err)
//	}
func ValidateJSON(data []byte) error {
	if err := ensureCompiler(); err != nil {
		return err
	}
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("error unmarshalling document: %w", err)
	}
	// validate using schema
	if err := schema.Validate(doc); err != nil {
		return wrapSchemaError(err)
	}

	if err := validateCommandRoots(doc); err != nil {
		return err
	}

	// Unmarshal into typed spec.Document and run logical validations
	specDoc, err := codec.UnmarshalJSON(data)
	if err != nil {
		return fmt.Errorf("error parsing document: %w", err)
	}

	return runLogicalValidations(specDoc)
}

// ValidateYAML validates a YAML-encoded OpenCLI spec document against the
// JSON Schema and applies additional logical checks.
//
// For example:
//
//	data, _ := os.ReadFile("my-cli.ocs.yaml")
//	if err := validate.ValidateYAML(data); err != nil {
//	    log.Fatal(err)
//	}
func ValidateYAML(data []byte) error {
	if err := ensureCompiler(); err != nil {
		return err
	}
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	// validate using schema
	if err := schema.Validate(doc); err != nil {
		return wrapSchemaError(err)
	}

	if err := validateCommandRoots(doc); err != nil {
		return err
	}

	// Unmarshal into typed spec.Document and run logical validations
	specDoc, err := codec.UnmarshalYAML(data)
	if err != nil {
		return fmt.Errorf("error parsing document: %w", err)
	}

	return runLogicalValidations(specDoc)
}

// validateCommandRoots checks that every key of `commands` starts with the CLI binary name
// (`info.binary`): the binary is the root command, and every other command is nested under it. The
// schema cannot relate a property name to another property's value, so this runs on the decoded
// document. A key's binary name is its first whitespace-separated token; what follows is the nested
// command names and the informational usage suffix.
func validateCommandRoots(doc any) error {
	root, ok := doc.(map[string]any)
	if !ok {
		return nil
	}
	info, _ := root["info"].(map[string]any)
	binary, _ := info["binary"].(string)
	commands, _ := root["commands"].(map[string]any)
	if binary == "" || len(commands) == 0 {
		return nil
	}
	keys := make([]string, 0, len(commands))
	for key := range commands {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fields := strings.Fields(key)
		if len(fields) == 0 || fields[0] != binary {
			return &ValidationError{
				Message: fmt.Sprintf("command '%s' must start with the CLI binary name '%s' (info.binary)", key, binary),
				Path:    "commands",
			}
		}
	}
	return nil
}

// runLogicalValidations performs logical validations beyond schema compliance
func runLogicalValidations(doc *spec.Document) error {
	// Extract defined config files from global section
	definedConfigFiles := make(map[string]bool)
	if doc.Global != nil {
		if doc.Global.Config.JSON != "" {
			definedConfigFiles["json"] = true
		}
		if doc.Global.Config.TOML != "" {
			definedConfigFiles["toml"] = true
		}
		if doc.Global.Config.YAML != "" {
			definedConfigFiles["yaml"] = true
		}
	}

	if doc.Global != nil {
		if err := validateExitCodes(doc.Global.ExitCodes); err != nil {
			return err
		}
	}

	// Validate global flags and record the names/aliases they reserve for every command
	globalFlagNames := make(map[string]string)
	// globalSources maps each alternative source a global flag reads to that flag
	globalSources := make(map[string]string)
	if doc.Global != nil {
		err := validateFlagList(doc.Global.Flags, func(i int) string {
			return fmt.Sprintf("global.flags[%d]", i)
		}, nil, nil)
		if err != nil {
			return err
		}
		for i, flag := range doc.Global.Flags {
			// global flags can read config-file sources like any other flag
			if err := validateFileReferences("", flag.Name, "global flag", i, flag.AltSources, definedConfigFiles); err != nil {
				return err
			}
			globalFlagNames[flag.Name] = flag.Name
			for _, source := range flag.AltSources {
				globalSources[source.String()] = flag.Name
			}
			for _, alias := range flag.Aliases {
				globalFlagNames[alias] = flag.Name
			}
		}
	}

	// Validate all commands recursively
	if doc.Commands != nil {
		var globalCodes []spec.ExitCode
		if doc.Global != nil {
			globalCodes = doc.Global.ExitCodes
		}
		if err := validateCommandTree(doc.Commands, definedConfigFiles, globalFlagNames, globalSources, spec.IndexExitCodes(globalCodes)); err != nil {
			return err
		}
	}

	return nil
}

// validateCommandTree recursively validates a command and its subcommands
func validateCommandTree(cmd *spec.CommandItem, definedConfigFiles map[string]bool, globalFlagNames, globalSources map[string]string, globalCodes spec.ExitCodeIndex) error {
	// Validate this command
	if err := validateCommand(cmd, definedConfigFiles, globalFlagNames, globalSources, globalCodes); err != nil {
		return err
	}

	// Validate all subcommands
	if cmd.Commands != nil {
		if err := validateSubcommandNames(cmd.Commands); err != nil {
			return err
		}
		for _, subcmd := range cmd.Commands {
			if err := validateCommandTree(subcmd, definedConfigFiles, globalFlagNames, globalSources, globalCodes); err != nil {
				return err
			}
		}
	}

	return nil
}

// validateSubcommandNames checks that, among sibling commands, no command name or alias is also the
// name or alias of another sibling. The names and aliases of one command's children share a single
// namespace because they are all typed in the same position of the command line.
func validateSubcommandNames(children []*spec.CommandItem) error {
	// owner maps each name and alias to the command that claims it
	owner := make(map[string]*spec.CommandItem)
	for _, child := range children {
		owner[child.Segment] = child
	}
	for _, child := range children {
		for j, alias := range child.Aliases {
			path := fmt.Sprintf("command '%s', aliases[%d]", child.CommandLine, j)
			if alias == child.Segment {
				return &ValidationError{
					Message: fmt.Sprintf("command alias '%s' is the same as the name of command '%s'", alias, child.CommandLine),
					Path:    path,
				}
			}
			if prev, taken := owner[alias]; taken {
				return &ValidationError{
					Message: fmt.Sprintf("command alias '%s' conflicts with command '%s'", alias, prev.CommandLine),
					Path:    path,
				}
			}
			owner[alias] = child
		}
	}
	return nil
}

// validateCommand performs validations on a single command
func validateCommand(cmd *spec.CommandItem, definedConfigFiles map[string]bool, globalFlagNames, globalSources map[string]string, globalCodes spec.ExitCodeIndex) error {
	// A command's exit codes document what that command can return. Unlike the global list they get no
	// implicit defaults, so they are only checked for duplicates within the list.
	exitCodesPath := fmt.Sprintf("command '%s', exitCodes", cmd.CommandLine)
	if err := validateExitCodeNames(cmd.ExitCodes, exitCodesPath); err != nil {
		return err
	}
	if err := validateExitCodeNumbers(cmd.ExitCodes, exitCodesPath); err != nil {
		return err
	}
	if err := validateCommandCodes(globalCodes, cmd.ExitCodes, exitCodesPath); err != nil {
		return err
	}

	// Validate positional arguments ordering
	if len(cmd.Args) > 0 {
		if err := validateArgumentOrdering(cmd); err != nil {
			return err
		}
		if err := validateArgumentConstraints(cmd); err != nil {
			return err
		}
	}

	if len(cmd.Flags) > 0 {
		if err := validateFlagFileReferences(cmd, definedConfigFiles); err != nil {
			return err
		}
		if err := validateFlagConstraints(cmd, globalFlagNames, globalSources); err != nil {
			return err
		}
	}

	// Validate group commands don't have args or flags
	if cmd.Kind == spec.CommandKindGroup {
		if len(cmd.Args) > 0 {
			return &ValidationError{
				Message: "group command cannot have arguments or a passthrough",
				Path:    fmt.Sprintf("command '%s'", cmd.CommandLine),
			}
		}
		if len(cmd.Flags) > 0 {
			return &ValidationError{
				Message: "group command cannot have flags",
				Path:    fmt.Sprintf("command '%s'", cmd.CommandLine),
			}
		}
	}

	return nil
}

// validateArgumentOrdering ensures required positional args don't come after optional ones
func validateArgumentOrdering(cmd *spec.CommandItem) error {
	seenOptional := false

	for i, arg := range cmd.Args {
		isRequired := arg.Required

		// If we've seen an optional argument, required args after it are invalid
		if seenOptional && isRequired {
			return &ValidationError{
				Message: fmt.Sprintf("required positional argument '%s' cannot come after optional arguments", arg.Name),
				Path:    fmt.Sprintf("command '%s', arg index %d", cmd.CommandLine, i),
			}
		}

		if !isRequired {
			seenOptional = true
		}
	}

	return nil
}

// validateArgumentConstraints checks that minItems/maxItems are only used with variadic args and
// that at most one positional argument is variadic and it is the last one. Passthrough arguments
// (those after `--`) form a separate group and are exempt from the ordering rules.
func validateArgumentConstraints(cmd *spec.CommandItem) error {
	variadicIdx := -1
	lastPositionalIdx := -1
	for i, arg := range cmd.Args {
		if arg.Passthrough {
			continue
		}
		lastPositionalIdx = i
		if !arg.Variadic {
			continue
		}
		if variadicIdx >= 0 {
			return &ValidationError{
				Message: fmt.Sprintf("argument '%s' is variadic but '%s' is already variadic; only one variadic argument may be declared", arg.Name, cmd.Args[variadicIdx].Name),
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}
		variadicIdx = i
	}
	if variadicIdx >= 0 && variadicIdx != lastPositionalIdx {
		return &ValidationError{
			Message: fmt.Sprintf("variadic argument '%s' must be the last positional argument", cmd.Args[variadicIdx].Name),
			Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, variadicIdx),
		}
	}

	names := make(map[string]int)
	for i, arg := range cmd.Args {
		// A name becomes a field of the generated arguments type, so it cannot be empty (the schema
		// rejects it too; this covers documents that did not come through the schema).
		if arg.Name == "" {
			what := "argument name must not be empty"
			if arg.Passthrough {
				what = "passthrough name must not be empty"
			}
			return &ValidationError{
				Message: what,
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}
		if prev, exists := names[arg.Name]; exists {
			what := "duplicate argument name '%s' (also defined at index %d)"
			if arg.Passthrough {
				what = "passthrough name '%s' is already the name of an argument (index %d)"
			}
			return &ValidationError{
				Message: fmt.Sprintf(what, arg.Name, prev),
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}
		names[arg.Name] = i
	}

	for i, arg := range cmd.Args {
		// Check the argument-level rules (a default needs an optional, non-variadic, non-passthrough argument)
		if err := validateArgumentRules(arg); err != nil {
			return &ValidationError{
				Message: err.Error(),
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}
		if !defaultMatchesChoices(arg.Default, arg.Choices) {
			return &ValidationError{
				Message: fmt.Sprintf("argument '%s' has default %v, which is not one of its choices", arg.Name, arg.Default),
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}

		// Check minItems/maxItems are only used with variadic
		if (arg.MinItems > 0 || arg.MaxItems > 0) && !arg.Variadic {
			var field string
			if arg.MinItems > 0 {
				field = "minItems"
			} else {
				field = "maxItems"
			}
			return &ValidationError{
				Message: fmt.Sprintf("argument '%s' has %s but is not variadic", arg.Name, field),
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}

		// Check minItems <= maxItems if both are specified
		if arg.Variadic && arg.MinItems > 0 && arg.MaxItems > 0 && arg.MinItems > arg.MaxItems {
			return &ValidationError{
				Message: fmt.Sprintf("argument '%s' has minItems (%d) greater than maxItems (%d)", arg.Name, arg.MinItems, arg.MaxItems),
				Path:    fmt.Sprintf("command '%s', args[%d]", cmd.CommandLine, i),
			}
		}
	}
	return nil
}

// validateFlagFileReferences checks that config-file path sources ($.a.b) have a global config defined
func validateFlagFileReferences(cmd *spec.CommandItem, definedConfigFiles map[string]bool) error {
	for i, flag := range cmd.Flags {
		if err := validateFileReferences(cmd.CommandLine, flag.Name, "flag", i, flag.AltSources, definedConfigFiles); err != nil {
			return err
		}
	}
	return nil
}

// validateFileReferences checks that config-file path sources ($.a.b) have a global config defined
func validateFileReferences(cmdLine, itemName, itemType string, index int, altSources []spec.AlternativeSource, definedConfigFiles map[string]bool) error {
	for j, source := range altSources {
		if source.Type == spec.AltSourceFile {
			// Verify that at least one config file is defined globally
			if len(definedConfigFiles) == 0 {
				return &ValidationError{
					Message: fmt.Sprintf("%s '%s' references a config path source but no config files are defined in global.config", itemType, itemName),
					Path:    altSourcePath(cmdLine, itemType, index, j),
				}
			}
		}
	}
	return nil
}

// altSourcePath locates an alternative source. Global flags have no command, so their path is
// `global.flags[i]`, matching the other errors about them.
func altSourcePath(cmdLine, itemType string, index, source int) string {
	if cmdLine == "" {
		return fmt.Sprintf("global.flags[%d].alternativeSources[%d]", index, source)
	}
	return fmt.Sprintf("command '%s', %s[%d].alternativeSources[%d]", cmdLine, itemType, index, source)
}

// validateFlagConstraints validates the flags of a command, including that none of them reuse a name
// or alias reserved by a global flag (global flags are inherited by every command).
func validateFlagConstraints(cmd *spec.CommandItem, globalFlagNames, globalSources map[string]string) error {
	return validateFlagList(cmd.Flags, func(i int) string {
		return fmt.Sprintf("command '%s', flags[%d]", cmd.CommandLine, i)
	}, globalFlagNames, globalSources)
}

// validateFlagList checks one scope of flags (the global flags, or the flags of one command):
//   - names and aliases are unique within the scope
//   - nothing collides with a name or alias of a global flag (`globalFlagNames`, nil for the global
//     scope itself), since global flags are available on every command
//   - minItems/maxItems are only used with variadic flags, and minItems <= maxItems
//   - type-specific rules, e.g.: count flags cannot be variadic or define choices
//
// location renders the error path prefix for the flag at the given index.
func validateFlagList(flags []spec.FlagItem, location func(i int) string, globalFlagNames, globalSources map[string]string) error {
	// sources maps each alternative source in this scope to the flag that reads it
	sources := make(map[string]string)
	// seen holds every name and alias in this scope; names and aliases share one namespace
	seen := make(map[string]int)

	for i, flag := range flags {
		flagName := flag.Name
		if flagName == "" {
			continue
		}

		if prevIdx, exists := seen[flagName]; exists {
			return &ValidationError{
				Message: fmt.Sprintf("duplicate flag name '%s' (also defined at index %d)", flagName, prevIdx),
				Path:    location(i),
			}
		}
		if owner, exists := globalFlagNames[flagName]; exists {
			return &ValidationError{
				Message: fmt.Sprintf("flag name '%s' conflicts with global flag '%s'", flagName, owner),
				Path:    location(i),
			}
		}
		seen[flagName] = i

		// Check aliases
		for _, alias := range flag.Aliases {
			if alias == "" {
				continue
			}

			if prevIdx, exists := seen[alias]; exists {
				return &ValidationError{
					Message: fmt.Sprintf("duplicate flag alias '%s' (already defined at index %d)", alias, prevIdx),
					Path:    location(i) + ".aliases",
				}
			}
			if owner, exists := globalFlagNames[alias]; exists {
				return &ValidationError{
					Message: fmt.Sprintf("flag alias '%s' conflicts with global flag '%s'", alias, owner),
					Path:    location(i) + ".aliases",
				}
			}
			seen[alias] = i
		}

		if err := validateAltSourceUniqueness(flag, sources, globalSources); err != nil {
			return &ValidationError{Message: err.Error(), Path: location(i)}
		}

		// Check type-specific rules (e.g.: count flags cannot be variadic or define choices)
		if err := ValidateFlag(flag); err != nil {
			return &ValidationError{
				Message: err.Error(),
				Path:    location(i),
			}
		}
		if !defaultMatchesChoices(flag.Default, flag.Choices) {
			return &ValidationError{
				Message: fmt.Sprintf("flag '%s' has default %v, which is not one of its choices", flagName, flag.Default),
				Path:    location(i),
			}
		}

		// Check minItems/maxItems are only used with variadic
		if (flag.MinItems > 0 || flag.MaxItems > 0) && !flag.Variadic {
			var field string
			if flag.MinItems > 0 {
				field = "minItems"
			} else {
				field = "maxItems"
			}
			return &ValidationError{
				Message: fmt.Sprintf("flag '%s' has %s but is not variadic", flagName, field),
				Path:    location(i),
			}
		}

		// Check minItems <= maxItems if both are specified
		if flag.Variadic && flag.MinItems > 0 && flag.MaxItems > 0 && flag.MinItems > flag.MaxItems {
			return &ValidationError{
				Message: fmt.Sprintf("flag '%s' has minItems (%d) greater than maxItems (%d)", flagName, flag.MinItems, flag.MaxItems),
				Path:    location(i),
			}
		}
	}

	return nil
}

// validateAltSourceUniqueness checks that a flag does not list the same alternative source twice
// and that no other flag in scope (or a global flag, `globalSources`) already reads it: two flags
// fed by one environment variable or config property would silently receive the same value.
// `sources` accumulates the sources of the flags seen so far in this scope.
func validateAltSourceUniqueness(flag spec.FlagItem, sources, globalSources map[string]string) error {
	own := make(map[string]bool, len(flag.AltSources))
	for _, source := range flag.AltSources {
		key := source.String()
		if own[key] {
			return fmt.Errorf("flag '%s' lists the alternative source '%s' more than once", flag.Name, key)
		}
		own[key] = true
		if other, taken := sources[key]; taken {
			return fmt.Errorf("flag '%s' reads the alternative source '%s', which flag '%s' already reads", flag.Name, key, other)
		}
		if other, taken := globalSources[key]; taken {
			return fmt.Errorf("flag '%s' reads the alternative source '%s', which global flag '%s' already reads", flag.Name, key, other)
		}
		sources[key] = flag.Name
	}
	return nil
}

// validateExitCodes checks that every exit code in global.exitCodes is unique, including the defaults
// of the generator categories left undeclared, and that no name is declared twice. Generated code
// resolves its exit codes by category, and a shared code would make two outcomes indistinguishable to
// the caller. Several codes may share a category.
func validateExitCodes(codes []spec.ExitCode) error {
	if err := validateExitCodeNames(codes, "global.exitCodes"); err != nil {
		return err
	}
	if _, err := spec.ResolveExitCodes(codes); err != nil {
		return &ValidationError{Message: err.Error(), Path: "global.exitCodes"}
	}
	return nil
}

// validateCommandCodes checks that a command's exit codes agree with the CLI-wide meaning of the same
// number and name: a command may restate a global code, but a number has one category (and one name)
// everywhere, and a name belongs to one number. Otherwise a caller reading the exit status would get a
// different answer depending on the command.
func validateCommandCodes(index spec.ExitCodeIndex, codes []spec.ExitCode, path string) error {
	for i, c := range codes {
		at := fmt.Sprintf("%s[%d]", path, i)
		if global, ok := index.ByCode[c.Code]; ok {
			if c.Category != global.Category {
				return &ValidationError{
					Message: fmt.Sprintf("exit code %d is the category %s here but %s in the CLI's global exit codes; a code means the same thing in every command", c.Code, c.Category, global.Category),
					Path:    at,
				}
			}
			if c.Name != "" && global.Name != "" && c.Name != global.Name {
				return &ValidationError{
					Message: fmt.Sprintf("exit code %d is named %s here but %s in the CLI's global exit codes; a code means the same thing in every command", c.Code, c.Name, global.Name),
					Path:    at,
				}
			}
		}
		if c.Name != "" {
			if byName, ok := index.ByName[c.Name]; ok && byName.Code != c.Code {
				return &ValidationError{
					Message: fmt.Sprintf("exit code name %s is code %d here but code %d in the CLI's global exit codes; a name belongs to one code", c.Name, c.Code, byName.Code),
					Path:    at,
				}
			}
		}
	}
	return nil
}

// validateExitCodeNumbers checks that no exit code number is declared twice in one list of exit codes.
// It adds no implicit defaults to the list: the global list is checked with them by
// spec.ResolveExitCodes, while a command's list only needs to be unambiguous on its own.
func validateExitCodeNumbers(codes []spec.ExitCode, path string) error {
	numbers := make(map[int]int)
	for i, c := range codes {
		if prev, exists := numbers[c.Code]; exists {
			return &ValidationError{
				Message: fmt.Sprintf("duplicate exit code %d (also defined at index %d); exit codes must be unique", c.Code, prev),
				Path:    fmt.Sprintf("%s[%d]", path, i),
			}
		}
		numbers[c.Code] = i
	}
	return nil
}

// validateExitCodeNames checks that no exit code goes by the same name twice in one list of exit codes. A
// code without a `name` goes by its category, so a category can have only one such code, and for the
// categories generated code raises itself that is the code generated code uses.
func validateExitCodeNames(codes []spec.ExitCode, path string) error {
	names := make(map[string]int)
	for i, c := range codes {
		name := c.EffectiveName()
		if prev, exists := names[name]; exists {
			msg := fmt.Sprintf("duplicate exit code name '%s' (also defined at index %d)", name, prev)
			if c.Name == "" {
				// an unnamed code goes by the name of its category
				msg = fmt.Sprintf("the category %s already has a code at index %d that goes by its name; give one of the two codes a `name`", c.Category, prev)
			}
			return &ValidationError{Message: msg, Path: fmt.Sprintf("%s[%d]", path, i)}
		}
		names[name] = i
	}
	return nil
}
