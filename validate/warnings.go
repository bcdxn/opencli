package validate

import (
	"fmt"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

// Warnings returns advisory findings about a document: things that are valid but probably not what the
// author meant. A document with warnings is still valid and generates the same code and docs.
//
// It currently reports a `required` flag that also has a `default`: a default always satisfies the
// requirement, so `required` has no effect on that flag.
func Warnings(doc *spec.Document) []string {
	var warnings []string
	if doc.Global != nil {
		for i, flag := range doc.Global.Flags {
			if w := requiredWithDefault(flag, fmt.Sprintf("global.flags[%d]", i)); w != "" {
				warnings = append(warnings, w)
			}
		}
	}
	if doc.Commands != nil {
		warnings = append(warnings, commandWarnings(doc.Commands)...)
	}
	return warnings
}

// WarningsJSON is Warnings for a JSON-encoded document. Call it on a document that passed ValidateJSON;
// one that cannot be parsed has no warnings.
func WarningsJSON(data []byte) []string {
	doc, err := codec.UnmarshalJSON(data)
	if err != nil {
		return nil
	}
	return Warnings(doc)
}

// WarningsYAML is Warnings for a YAML-encoded document. Call it on a document that passed ValidateYAML;
// one that cannot be parsed has no warnings.
func WarningsYAML(data []byte) []string {
	doc, err := codec.UnmarshalYAML(data)
	if err != nil {
		return nil
	}
	return Warnings(doc)
}

func commandWarnings(cmd *spec.CommandItem) []string {
	var warnings []string
	for i, flag := range cmd.Flags {
		if w := requiredWithDefault(flag, fmt.Sprintf("command '%s', flags[%d]", cmd.CommandLine, i)); w != "" {
			warnings = append(warnings, w)
		}
	}
	for _, child := range cmd.Commands {
		warnings = append(warnings, commandWarnings(child)...)
	}
	return warnings
}

func requiredWithDefault(flag spec.FlagItem, path string) string {
	if !flag.Required || flag.Default == nil {
		return ""
	}
	return fmt.Sprintf("%s: flag '%s' is required but also has a default, which always satisfies it; remove `required` or the `default`", path, flag.Name)
}
