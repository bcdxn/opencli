package validate

import (
	"fmt"
	"math"
	"reflect"

	"github.com/bcdxn/opencli/spec"
)

// ValidateFlag enforces the flag-level rules of the schema that are not captured by the Go types alone.
// A `count` flag MUST NOT be variadic or define `choices`, `minItems`, `maxItems`, `default` or
// `alternativeSources`.
func ValidateFlag(f spec.FlagItem) error {
	if !f.IsCount() {
		return validateChoiceTypes("flag", f.Name, f.Type, f.Choices)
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
	if err := validateChoiceTypes("argument", a.Name, a.Type, a.Choices); err != nil {
		return err
	}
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

// validateChoiceTypes checks that every choice of an argument or flag is a value of its declared type:
// a string for a string (or untyped) one, a whole number for an integer, a number for a number and a
// boolean for a boolean. Generated code compares the parsed value with the choices as typed values,
// so a choice of another type could never match (or would not compile).
func validateChoiceTypes(kind, name, typ string, choices []spec.Choice) error {
	seen := make(map[string]bool, len(choices))
	for _, c := range choices {
		// JSON Schema's uniqueItems only catches choices identical in every property; two choices with
		// the same value but different descriptions are still a duplicate.
		key := spec.ScalarString(c.Value)
		if seen[key] {
			return fmt.Errorf("%s %q: duplicate choice %v; choice values must be unique", kind, name, c.Value)
		}
		seen[key] = true
		if choiceHasType(c.Value, typ) {
			continue
		}
		want := typ
		switch typ {
		case "", "string":
			want = "a string"
		case "integer":
			want = "a whole number"
		case "number":
			want = "a number"
		case "boolean":
			want = "true or false"
		}
		return fmt.Errorf("%s %q: choice %v is not %s, which its type %q requires", kind, name, c.Value, want, orString(typ))
	}
	return nil
}

func orString(typ string) string {
	if typ == "" {
		return "string"
	}
	return typ
}

// choiceHasType reports whether a decoded choice value is a value of the given argument or flag type.
// Decoders give a whole number as an int, a uint or a float64 depending on the format.
func choiceHasType(v any, typ string) bool {
	rv := reflect.ValueOf(v)
	switch typ {
	case "", "string":
		return rv.Kind() == reflect.String
	case "boolean":
		return rv.Kind() == reflect.Bool
	case "number":
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64:
			return true
		}
	case "integer":
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return true
		case reflect.Float32, reflect.Float64:
			f := rv.Float()
			return f == math.Trunc(f) && !math.IsInf(f, 0)
		}
	}
	return false
}
