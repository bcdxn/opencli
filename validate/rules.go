package validate

import (
	"fmt"
	"reflect"

	"github.com/bcdxn/opencli/spec"
)

// ValidateFlag enforces the flag-level rules of the schema that are not captured by the Go types alone.
// A `count` flag MUST NOT be variadic or define `choices`, `minItems`, `maxItems`, `default` or
// `alternativeSources`.
func ValidateFlag(f spec.FlagItem) error {
	if !f.IsCount() {
		return nil
	}
	if f.Variadic {
		return fmt.Errorf("flag %q: a count flag cannot be variadic", f.Name)
	}
	if len(f.Choices) > 0 {
		return fmt.Errorf("flag %q: a count flag cannot define choices", f.Name)
	}
	if f.MinItems != 0 || f.MaxItems != 0 {
		return fmt.Errorf("flag %q: a count flag cannot define minItems or maxItems", f.Name)
	}
	if f.Default != nil {
		return fmt.Errorf("flag %q: a count flag cannot define a default (an absent count flag is always 0)", f.Name)
	}
	if len(f.AltSources) > 0 {
		return fmt.Errorf("flag %q: a count flag cannot define alternativeSources", f.Name)
	}
	return nil
}

// validateArgumentRules enforces the argument-level rules of the schema that are not captured by the Go types
// alone. An argument's `default` is only available for optional, non-variadic, non-passthrough
// arguments.
func validateArgumentRules(a spec.ArgumentItem) error {
	if a.Default == nil {
		return nil
	}
	switch {
	case a.Required:
		return fmt.Errorf("argument %q: a required argument cannot define a default", a.Name)
	case a.Variadic:
		return fmt.Errorf("argument %q: a variadic argument cannot define a default", a.Name)
	case a.Passthrough:
		return fmt.Errorf("argument %q: a passthrough argument cannot define a default", a.Name)
	}
	return nil
}

// defaultMatchesChoices reports whether a default value is one of the given choices. A default that
// is a list (the default of a variadic flag) matches when every element is a choice. It is always true
// when there are no choices or no default. Values are compared by their canonical text (see
// ScalarString), so the same number matches whichever Go type a decoder gave it.
func defaultMatchesChoices(def any, choices []spec.Choice) bool {
	if def == nil || len(choices) == 0 {
		return true
	}
	allowed := make(map[string]bool, len(choices))
	for _, c := range choices {
		allowed[spec.ScalarString(c.Value)] = true
	}
	rv := reflect.ValueOf(def)
	if rv.Kind() == reflect.Slice {
		for i := 0; i < rv.Len(); i++ {
			if !allowed[spec.ScalarString(rv.Index(i).Interface())] {
				return false
			}
		}
		return true
	}
	return allowed[spec.ScalarString(def)]
}
