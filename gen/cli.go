package gen

import (
	"fmt"
	"runtime/debug"

	"github.com/bcdxn/opencli/gen/internal/cli/cobra"
	"github.com/bcdxn/opencli/gen/internal/cli/codegen"
	"github.com/bcdxn/opencli/gen/internal/cli/urfavecli"
	"github.com/bcdxn/opencli/gen/internal/cli/yargs"
	"github.com/bcdxn/opencli/spec"
)

// CLIFramework is the target framework for CLI code generation.
//
// Use with [GenCLIWithFramework] to select a supported framework:
//
//	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.CobraFramework))
type CLIFramework string

const (
	// CobraFramework generates code for the github.com/spf13/cobra framework.
	CobraFramework CLIFramework = "COBRA"
	// YargsFramework generates code for the yargs Node.js framework.
	YargsFramework CLIFramework = "YARGS"
	// UrfaveCliFramework generates code for the github.com/urfave/cli/v3 framework.
	UrfaveCliFramework CLIFramework = "URFAVECLI"
)

// IsValid reports whether f is a supported CLIFramework.
func (f CLIFramework) IsValid() bool {
	return f == CobraFramework || f == YargsFramework || f == UrfaveCliFramework
}

// CLI generates framework-specific boilerplate code from an OpenCLI document.
// It returns a map of relative file paths (under gencli/) to their generated content,
// ready to be written to disk. All files belong to the gencli package.
//
// Example:
//
//	files, err := gen.CLI(doc, gen.GenCLIWithFramework(gen.YargsFramework))
//	if err != nil { return err }
//	for path, content := range files {
//	  fs.WriteFile(path, content, 0644)
//	}
func CLI(doc *spec.Document, options ...GenCLIOption) (map[string][]byte, error) {
	moduleVersion := "unknown version"

	if doc == nil {
		return nil, fmt.Errorf("provided specification document was nil")
	}

	if err := validateNoGroupFlagsArgs(doc); err != nil {
		return nil, err
	}

	if bi, ok := debug.ReadBuildInfo(); ok {
		if bi.Main.Version != "" {
			moduleVersion = bi.Main.Version
		}
	}

	opts := &genCLIOptions{
		Framework: CobraFramework,
		Options:   codegen.Options{ModuleVersion: moduleVersion, Strict: true},
	}
	for _, option := range options {
		option(opts)
	}

	if !opts.Framework.IsValid() {
		return nil, fmt.Errorf("invalid CLI framework: %s", opts.Framework)
	}

	switch opts.Framework {
	case CobraFramework:
		return cobra.Generate(doc, &opts.Options)
	case YargsFramework:
		return yargs.Generate(doc, &opts.Options)
	case UrfaveCliFramework:
		return urfavecli.Generate(doc, &opts.Options)
	}

	return nil, fmt.Errorf("unsupported CLI framework: %s", opts.Framework)
}

// validateNoGroupFlagsArgs ensures no group command declares arguments or flags.
// Group commands are pure containers for subcommands; generated code has nowhere
// to read their args/flags from as opencli spec does not support the concept of
// persisted flags outside of global flags (and the cobra template would emit flag
// bindings referencing undeclared variables). This mirrors the rule enforced by the
// validate package so generation fails cleanly even when callers skip validation,
// using the same group predicate as the generators.
// This could be something we remove in the future if we want to support persisted flags
func validateNoGroupFlagsArgs(doc *spec.Document) error {
	var walk func(cmd *spec.CommandItem) error
	walk = func(cmd *spec.CommandItem) error {
		if cmd == nil {
			return nil
		}
		isGroup := cmd.Kind == spec.CommandKindGroup || len(cmd.Commands) > 0
		if isGroup && (len(cmd.Flags) > 0 || len(cmd.Args) > 0) {
			name := cmd.CommandLine
			if name == "" {
				name = cmd.Segment
			}
			return fmt.Errorf("command %q: group commands cannot have arguments or flags", name)
		}
		for _, subcmd := range cmd.Commands {
			if err := walk(subcmd); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(doc.Commands)
}

/* Functional Options
------------------------------------------------------------------------------------------------- */

// GenCLIOption is a functional option to configure the CLI function.
type GenCLIOption func(*genCLIOptions)

// GenCLIWithFramework sets the target CLI framework.
func GenCLIWithFramework(f CLIFramework) GenCLIOption {
	return func(opts *genCLIOptions) {
		opts.Framework = f
	}
}

// GenCLIWithStrict controls whether generated yargs CLIs reject input yargs would otherwise accept
// silently: unknown flags, unknown subcommands and values that are not numbers for number and
// integer flags. It defaults to true, matching the generated cobra and urfave/cli CLIs, which always
// reject these; pass false to keep yargs' lenient parsing. Other frameworks ignore it.
func GenCLIWithStrict(strict bool) GenCLIOption {
	return func(opts *genCLIOptions) {
		opts.Strict = strict
	}
}

// genCLIOptions holds the configuration for CLI generation: the framework, which selects the
// generator, and the options handed to it.
type genCLIOptions struct {
	Framework CLIFramework
	codegen.Options
}
