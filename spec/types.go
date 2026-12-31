package spec

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

//go:generate go run ../internal/genschema -schema ../spec.schema.json -out schema_version_gen.go

// Document represents the top-level OpenCLI document.
type Document struct {
	OpenCLIVersion string
	Info           Info
	Install        []InstallMethod
	Global         *Global
	Commands       *CommandItem
}

type Info struct {
	Title       string   `json:"title" yaml:"title"`
	Summary     string   `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	License     *License `json:"license,omitempty" yaml:"license,omitempty"`
	Contact     *Contact `json:"contact,omitempty" yaml:"contact,omitempty"`
	Binary      string   `json:"binary" yaml:"binary"`
	Version     string   `json:"version" yaml:"version"`
}

type License struct {
	Name   string `json:"name" yaml:"name"`
	SpdxID string `json:"spdxId,omitempty" yaml:"spdxId,omitempty"`
	URL    string `json:"url,omitempty" yaml:"url,omitempty"`
}

type Contact struct {
	Name  string `json:"name,omitempty" yaml:"name,omitempty"`
	Email string `json:"email,omitempty" yaml:"email,omitempty"`
	URL   string `json:"url,omitempty" yaml:"url,omitempty"`
}

type InstallMethod struct {
	Name        string `json:"name" yaml:"name"`
	Command     string `json:"command,omitempty" yaml:"command,omitempty"`
	URL         string `json:"url,omitempty" yaml:"url,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type Global struct {
	ExitCodes []ExitCode    `json:"exitCodes,omitempty" yaml:"exitCodes,omitempty"`
	Config    Configuration `json:"config" yaml:"config"`
	Flags     []FlagItem    `json:"flags,omitempty" yaml:"flags,omitempty"`
}

type ExitCode struct {
	Code int `json:"code" yaml:"code"`
	// Category is one of the closed set of exit code categories (e.g. BAD_USER_INPUT_ERROR); several
	// codes may share one.
	Category string `json:"category" yaml:"category"`
	// Name optionally identifies this specific code (SCREAMING_SNAKE_CASE, e.g. INVALID_CONFIG).
	Name        string `json:"name,omitempty" yaml:"name,omitempty"`
	Summary     string `json:"summary" yaml:"summary"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type Configuration struct {
	JSON string `json:"json,omitempty" yaml:"json,omitempty"`
	TOML string `json:"toml,omitempty" yaml:"toml,omitempty"`
	YAML string `json:"yaml,omitempty" yaml:"yaml,omitempty"`
}

type CommandItem struct {
	Segment        string // the single command segment, e.g.: petstore pets add --> `add`
	Derived        bool   // Command was derived from internal segments when unmarshalling a spec-compliant OpenCLI doc and not explicitly declared
	CommandLineRaw string // the literal command line string defined in the spec-compliant document
	CommandLine    string // the parsed command line without {commands}, <arguments>, [flags], etc.
	Summary        string
	Description    string
	Aliases        []string
	Args           []ArgumentItem
	Flags          []FlagItem
	Hidden         bool
	Kind           CommandKind
	ExitCodes      []ExitCode
	Examples       []Example
	Commands       []*CommandItem
	// Properties set during post processing of unmarshalling
	VisibleArgs              bool
	VisibleFlags             bool
	VisibleChildren          bool
	VisibleChildrenArgs      bool
	VisibleChildrenFlags     bool
	VisiblePassthroughArgs   bool
	CommandModifiers         []string
	ArgsModifiers            []string
	PassthroughArgsModifiers []string
	FlagsModifiers           []string
}

// PassthroughItem is a command's `passthrough` declaration: it documents the values after the `--`
// terminator, which the command forwards untouched to an underlying tool.
type PassthroughItem struct {
	Name        string `json:"name" yaml:"name"`
	Summary     string `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

// PassthroughArgument returns the argument entry a command's passthrough takes in a CommandItem's Args:
// a string argument flagged Passthrough. It is always the last entry.
func (p PassthroughItem) PassthroughArgument() ArgumentItem {
	return ArgumentItem{
		Name:        p.Name,
		Type:        TypeString,
		Summary:     p.Summary,
		Description: p.Description,
		Passthrough: true,
	}
}

type ArgumentItem struct {
	Name        string   `json:"name" yaml:"name"`
	Type        string   `json:"type,omitempty" yaml:"type,omitempty"`
	Variadic    bool     `json:"variadic,omitempty" yaml:"variadic,omitempty"`
	MinItems    int      `json:"minItems,omitempty" yaml:"minItems,omitempty"`
	MaxItems    int      `json:"maxItems,omitempty" yaml:"maxItems,omitempty"`
	Summary     string   `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool     `json:"required,omitempty" yaml:"required,omitempty"`
	Default     any      `json:"default,omitempty" yaml:"default,omitempty"`
	Hidden      bool     `json:"hidden,omitempty" yaml:"hidden,omitempty"`
	Choices     []Choice `json:"choices,omitempty" yaml:"choices,omitempty"`
	// Passthrough marks the entry the codec derives from a command's `passthrough` declaration: the
	// values after the `--` terminator, which are not positional arguments. It is part of the in-memory
	// view only (code generators and help treat the passthrough as the command's last argument) and is
	// never read from or written to a document, where `passthrough` lives on the command.
	Passthrough bool `json:"-" yaml:"-"`
}

type FlagItem struct {
	Name        string              `json:"name" yaml:"name"`
	Aliases     []string            `json:"aliases,omitempty" yaml:"aliases,omitempty"`
	Type        string              `json:"type" yaml:"type"`
	Variadic    bool                `json:"variadic" yaml:"variadic,omitempty"`
	MinItems    int                 `json:"minItems,omitempty" yaml:"minItems,omitempty"`
	MaxItems    int                 `json:"maxItems,omitempty" yaml:"maxItems,omitempty"`
	Summary     string              `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string              `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool                `json:"required,omitempty" yaml:"required,omitempty"`
	Default     any                 `json:"default,omitempty" yaml:"default,omitempty"`
	Hidden      bool                `json:"hidden,omitempty" yaml:"hidden,omitempty"`
	Choices     []Choice            `json:"choices,omitempty" yaml:"choices,omitempty"`
	AltSources  []AlternativeSource `json:"alternativeSources,omitempty" yaml:"alternativeSources,omitempty"`
}

// Flag and argument type names as defined by the `ArgumentType` and `FlagType` definitions in the schema.
const (
	TypeString  = "string"
	TypeNumber  = "number"
	TypeInteger = "integer"
	TypeBoolean = "boolean"
	// TypeCount is only valid for flags. A count flag resolves to a single non-negative integer; each
	// occurrence of the flag (e.g.: `-vvv` or `--verbose --verbose --verbose`) increments the value by
	// one. Explicit values (e.g.: `--verbose=3`) are not supported equally by all frameworks; best to avoid.
	TypeCount = "count"
)

// IsCount reports whether the flag is a `count` flag.
func (f FlagItem) IsCount() bool {
	return f.Type == TypeCount
}

// Validate enforces the flag-level rules of the schema that are not captured by the Go types alone.
// A `count` flag MUST NOT be variadic or define `choices`, `minItems`, `maxItems`, `default` or
// `alternativeSources`.
func (f FlagItem) Validate() error {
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

// Validate enforces the argument-level rules of the schema that are not captured by the Go types
// alone. An argument's `default` is only available for optional, non-variadic, non-passthrough
// arguments.
func (a ArgumentItem) Validate() error {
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

// ScalarString returns the canonical text of a decoded scalar: a string as is, a boolean as true or
// false, and an integer or float in plain decimal notation with no exponent and no trailing zeros.
// Decoders represent the same literal differently (1000000 arrives as int64, uint64 or float64), and
// fmt prints a float64 of 1e6 as `1e+06` but an int64 of the same value as `1000000`, so two values
// are compared, and a value is turned into generated code or text, through this form instead.
func ScalarString(v any) string {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Invalid:
		return ""
	case reflect.String:
		return rv.String()
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'f', -1, rv.Type().Bits())
	}
	return fmt.Sprint(v)
}

// DefaultMatchesChoices reports whether a default value is one of the given choices. A default that
// is a list (the default of a variadic flag) matches when every element is a choice. It is always true
// when there are no choices or no default. Values are compared by their canonical text (see
// ScalarString), so the same number matches whichever Go type a decoder gave it.
func DefaultMatchesChoices(def any, choices []Choice) bool {
	if def == nil || len(choices) == 0 {
		return true
	}
	allowed := make(map[string]bool, len(choices))
	for _, c := range choices {
		allowed[ScalarString(c.Value)] = true
	}
	rv := reflect.ValueOf(def)
	if rv.Kind() == reflect.Slice {
		for i := 0; i < rv.Len(); i++ {
			if !allowed[ScalarString(rv.Index(i).Interface())] {
				return false
			}
		}
		return true
	}
	return allowed[ScalarString(def)]
}

type Choice struct {
	// Value can be a string, float64, or bool due to the schema's mixed types.
	Value       any    `json:"value"`
	Description string `json:"description,omitempty"`
}

// Alternative source kinds. In a document an alternative source is a single string (see
// ParseAlternativeSource); in memory it is split into one of these kinds and its property.
const (
	// AltSourceEnv is an environment variable, written `$NAME` in a document.
	AltSourceEnv = "$ENV"
	// AltSourceFile is a property in a config file, written `$.dot.separated.keys` in a document.
	AltSourceFile = "$FILE"
)

var (
	altSourceEnvPattern  = regexp.MustCompile(`^\$([A-Za-z_][A-Za-z0-9_]*)$`)
	altSourceFilePattern = regexp.MustCompile(`^\$(?:\.[A-Za-z0-9_-]+)+$`)
)

// AlternativeSource is a place to read a flag value from when it is not given on the command line.
// In an OpenCLI document it is a string: `$NAME` for an environment variable (Type AltSourceEnv,
// Property `NAME`) or `$.a.b` for a config-file property (Type AltSourceFile, Property `$.a.b`).
type AlternativeSource struct {
	Type     string
	Property string
}

// ParseAlternativeSource parses the string form of an alternative source.
func ParseAlternativeSource(s string) (AlternativeSource, error) {
	if m := altSourceEnvPattern.FindStringSubmatch(s); m != nil {
		return AlternativeSource{Type: AltSourceEnv, Property: m[1]}, nil
	}
	if altSourceFilePattern.MatchString(s) {
		return AlternativeSource{Type: AltSourceFile, Property: s}, nil
	}
	return AlternativeSource{}, fmt.Errorf("invalid alternative source %q: expected $NAME (environment variable) or $.key.path (config file property)", s)
}

// String returns the document form of the alternative source: `$NAME` or `$.key.path`.
func (a AlternativeSource) String() string {
	if a.Type == AltSourceEnv {
		return "$" + a.Property
	}
	return a.Property
}

// MarshalJSON encodes the alternative source as its string form.
func (a AlternativeSource) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

// UnmarshalJSON decodes the alternative source from its string form.
func (a *AlternativeSource) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("alternative source must be a string: %w", err)
	}
	parsed, err := ParseAlternativeSource(s)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

// MarshalYAML encodes the alternative source as its string form.
func (a AlternativeSource) MarshalYAML() (any, error) {
	return a.String(), nil
}

// UnmarshalYAML decodes the alternative source from its string form.
func (a *AlternativeSource) UnmarshalYAML(unmarshal func(any) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return fmt.Errorf("alternative source must be a string: %w", err)
	}
	parsed, err := ParseAlternativeSource(s)
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

type Example struct {
	Title   string `json:"title" yaml:"title"`
	Content string `json:"content" yaml:"content"`
}

type CommandKind string

var (
	CommandKindGroup  CommandKind = "group"
	CommandKindAction CommandKind = "action"
)

func (c CommandKind) String() string {
	return string(c)
}

// Exit code categories the generators raise themselves.
const (
	ExitCategoryOK           = "OK"
	ExitCategoryInternal     = "INTERNAL_CLI_ERROR"
	ExitCategoryBadUserInput = "BAD_USER_INPUT_ERROR"
)

// NamedExitCode is a declared exit code that has a `name`, for which generated code emits a constant.
type NamedExitCode struct {
	Name  string // as declared, e.g. INVALID_CONFIG
	Const string // the constant's identifier suffix, e.g. InvalidConfig
	Code  int
}

// ResolvedExitCodes are the exit codes generated code raises: success, an internal CLI error and bad
// user input, plus the codes the spec gives a name.
type ResolvedExitCodes struct {
	OK           int
	Internal     int
	BadUserInput int
	// Named lists, in declaration order, every code that has a name.
	Named []NamedExitCode
}

// builtinExitConstNames are the constant identifier suffixes generated code already uses (e.g.
// ExitCodeOK, ExitCodeInternalErr); a named exit code may not reuse one.
var builtinExitConstNames = map[string]bool{"OK": true, "InternalErr": true, "BadUserInputErr": true}

// ExitCodeConstName converts an exit code name such as INVALID_CONFIG to the identifier suffix used
// for its generated constant, e.g. InvalidConfig.
func ExitCodeConstName(name string) string {
	var b strings.Builder
	for _, part := range strings.Split(name, "_") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		b.WriteString(strings.ToLower(part[1:]))
	}
	return b.String()
}

// ResolveExitCodes maps the categories generated code can raise (OK, INTERNAL_CLI_ERROR and
// BAD_USER_INPUT_ERROR) to their codes in the spec. When several codes share a category the first one
// declared is used. A category the spec does not declare keeps its default of 0, 1 or 2 respectively.
// Codes that have a name are returned in Named.
//
// It returns an error when a code in the OK category is not 0, or code 0 is in another category (success
// is always exit code 0), and when any two codes collide. The comparison covers every declared code, whatever
// its category, plus the defaults still in effect for the generator categories the spec leaves out, so
// a declared code that happens to equal such a default is rejected too. It also rejects names that
// would produce the same constant, or the same constant as one generated code already uses.
func ResolveExitCodes(codes []ExitCode) (ResolvedExitCodes, error) {
	v := ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2}
	// Success is exactly code 0: the schema requires the OK category for code 0 and no other. Check
	// every declared code, including the ones the first-declared-wins rule below skips, so a document
	// that did not come through the schema cannot make generated code exit with a success status other
	// than 0, or report 0 for a failure.
	for _, c := range codes {
		if c.Category == ExitCategoryOK && c.Code != 0 {
			return v, fmt.Errorf("exit code %d has the category OK, but success is always exit code 0", c.Code)
		}
		if c.Code == 0 && c.Category != ExitCategoryOK {
			return v, fmt.Errorf("exit code 0 has the category %s, but exit code 0 is always the category OK", c.Category)
		}
	}
	declared := make(map[string]bool)
	for _, c := range codes {
		if declared[c.Category] {
			continue // the first code declared for a category wins
		}
		declared[c.Category] = true
		switch c.Category {
		case ExitCategoryOK:
			v.OK = c.Code
		case ExitCategoryInternal:
			v.Internal = c.Code
		case ExitCategoryBadUserInput:
			v.BadUserInput = c.Code
		}
	}

	// users maps each code to the label of whatever holds it ("(default)" marks an undeclared category).
	users := make(map[int]string)
	claim := func(code int, label string) error {
		if prev, taken := users[code]; taken {
			return fmt.Errorf("exit code %d is used by both %s and %s; exit codes must be unique (categories missing from global.exitCodes default to OK=0, INTERNAL_CLI_ERROR=1, BAD_USER_INPUT_ERROR=2)", code, prev, label)
		}
		users[code] = label
		return nil
	}
	label := func(c ExitCode) string {
		if c.Name != "" {
			return c.Name
		}
		return c.Category
	}
	for _, c := range codes {
		if err := claim(c.Code, label(c)); err != nil {
			return v, err
		}
	}
	for _, d := range []struct {
		category string
		code     int
	}{{ExitCategoryOK, v.OK}, {ExitCategoryInternal, v.Internal}, {ExitCategoryBadUserInput, v.BadUserInput}} {
		if declared[d.category] {
			continue
		}
		if err := claim(d.code, d.category+" (default)"); err != nil {
			return v, err
		}
	}

	consts := make(map[string]string)
	for _, c := range codes {
		if c.Name == "" {
			continue
		}
		id := ExitCodeConstName(c.Name)
		if builtinExitConstNames[id] {
			return v, fmt.Errorf("exit code name %q would generate the constant %q, which generated code already uses; choose another name", c.Name, id)
		}
		if prev, taken := consts[id]; taken {
			return v, fmt.Errorf("exit code names %q and %q both generate the constant %q; names must be distinct", prev, c.Name, id)
		}
		consts[id] = c.Name
		v.Named = append(v.Named, NamedExitCode{Name: c.Name, Const: id, Code: c.Code})
	}
	return v, nil
}
