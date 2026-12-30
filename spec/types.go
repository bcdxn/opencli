package spec

import (
	"encoding/json"
	"fmt"
	"regexp"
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
	Code        int    `json:"code" yaml:"code"`
	Status      string `json:"status" yaml:"status"`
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
	Passthrough bool     `json:"passthrough,omitempty" yaml:"passthrough,omitempty"`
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

// ResolvedExitCodes are the exit codes generated code raises: success, an internal CLI error and bad
// user input.
type ResolvedExitCodes struct {
	OK           int
	Internal     int
	BadUserInput int
}

// ResolveExitCodes maps the statuses generated code can raise (OK, INTERNAL_CLI_ERROR and
// BAD_USER_INPUT_ERROR) to their codes in the spec. A status the spec does not declare keeps its
// default of 0, 1 or 2 respectively.
//
// It returns an error when any two codes collide. The comparison covers every declared code, whatever
// its status, plus the defaults still in effect for the generator statuses the spec leaves out, so a
// declared code that happens to equal such a default is rejected too.
func ResolveExitCodes(codes []ExitCode) (ResolvedExitCodes, error) {
	v := ResolvedExitCodes{OK: 0, Internal: 1, BadUserInput: 2}
	declared := make(map[string]bool)
	for _, c := range codes {
		declared[c.Status] = true
		switch c.Status {
		case "OK":
			v.OK = c.Code
		case "INTERNAL_CLI_ERROR":
			v.Internal = c.Code
		case "BAD_USER_INPUT_ERROR":
			v.BadUserInput = c.Code
		}
	}

	// users maps each code to the status that holds it ("(default)" marks an undeclared status).
	users := make(map[int]string)
	claim := func(code int, label string) error {
		if prev, taken := users[code]; taken {
			return fmt.Errorf("exit code %d is used by both %s and %s; exit codes must be unique (statuses missing from global.exitCodes default to OK=0, INTERNAL_CLI_ERROR=1, BAD_USER_INPUT_ERROR=2)", code, prev, label)
		}
		users[code] = label
		return nil
	}
	for _, c := range codes {
		if err := claim(c.Code, c.Status); err != nil {
			return v, err
		}
	}
	for _, d := range []struct {
		status string
		code   int
	}{{"OK", v.OK}, {"INTERNAL_CLI_ERROR", v.Internal}, {"BAD_USER_INPUT_ERROR", v.BadUserInput}} {
		if declared[d.status] {
			continue
		}
		if err := claim(d.code, d.status+" (default)"); err != nil {
			return v, err
		}
	}
	return v, nil
}
