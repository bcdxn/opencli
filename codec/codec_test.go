package codec_test

import (
	"bytes"
	_ "embed"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/spec"
)

//go:generate mkdir -p out
//go:generate cp -r ../examples/petstore-cli.ocs.json ./out/petstore-cli.ocs.json
//go:generate cp -r ../examples/petstore-cli.ocs.yaml ./out/petstore-cli.ocs.yaml

var (
	goldenJSON = "testdata/expected.json"
	goldenYAML = "testdata/expected.yaml"
)

//go:embed out/petstore-cli.ocs.yaml
var exampleYAML []byte

//go:embed out/petstore-cli.ocs.json
var exampleJSON []byte

var update = flag.Bool("update", false, "update golden files for CLI generation tests")

func TestUnmarshalYAML(t *testing.T) {
	d, err := codec.UnmarshalYAML(exampleYAML)
	if err != nil {
		t.Fatalf("unmarshal yaml failed: %v", err)
	}
	validateSpec(t, d)
}

func TestUnmarshalJSON(t *testing.T) {
	d, err := codec.UnmarshalJSON(exampleJSON)
	if err != nil {
		t.Fatalf("unmarshal json failed: %v", err)
	}
	validateSpec(t, d)
}

func TestMarshalJSON(t *testing.T) {
	doc, err := codec.UnmarshalJSON(exampleJSON)
	if err != nil {
		t.Fatalf("unmarshal json failed: %v", err)
	}

	actual, err := codec.MarshalJSON(doc)
	if err != nil {
		t.Fatalf("marshal json failed: %v", err)
	}

	if *update {
		if err := os.MkdirAll(filepath.Dir(goldenJSON), 0755); err != nil {
			t.Fatalf("failed to create golden dir for %s: %v", goldenJSON, err)
		}
		if err := os.WriteFile(goldenJSON, actual, 0644); err != nil {
			t.Fatalf("failed to write golden file %s: %v", goldenJSON, err)
		}
	}

	expected, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatalf("error writing output file: %v", err)
	}

	if !bytes.Equal(actual, expected) {
		t.Fatalf("marshaled JSON content does not match")
	}
}

func TestMarshalYAML(t *testing.T) {
	doc, err := codec.UnmarshalYAML(exampleYAML)
	if err != nil {
		t.Fatalf("unmarshal yaml failed: %v", err)
	}

	actual, err := codec.MarshalYAML(doc)
	if err != nil {
		t.Fatalf("marshal yaml failed: %v", err)
	}

	if *update {
		if err := os.MkdirAll(filepath.Dir(goldenYAML), 0755); err != nil {
			t.Fatalf("failed to create golden dir for %s: %v", goldenYAML, err)
		}
		if err := os.WriteFile(goldenYAML, actual, 0644); err != nil {
			t.Fatalf("failed to write golden file %s: %v", goldenYAML, err)
		}
	}

	expected, err := os.ReadFile("testdata/expected.yaml")
	if err != nil {
		t.Fatalf("error writing output file: %v", err)
	}

	if !bytes.Equal(actual, expected) {
		t.Fatalf("marshaled YAML content does not match")
	}
}

func validateSpec(t *testing.T, d *spec.Document) {
	t.Helper()

	if d.Info.Title != "PetStore CLI" {
		t.Fatalf("unexpected title: %s", d.Info.Title)
	}

	if d.Commands == nil {
		t.Fatal("expected root commands to be built, got nil")
	}

	root := d.Commands
	if root.Segment != "petstore" {
		t.Fatalf("expected root segment petstore, got %s", root.Segment)
	}
	if root.CommandLine != "petstore" {
		t.Fatalf("expected root command line petstore, got %s", root.CommandLine)
	}
	// the root is explicitly defined to be of kind 'group'
	if root.Kind != spec.CommandKindGroup {
		t.Fatalf("expected root command to be a grouping, got %s", root.Kind)
	}

	if got := len(root.Commands); got != 4 {
		t.Fatalf("expected 4 root subcommands, got %d", got)
	}

	list := findSubcommand(root, "list")
	if list == nil {
		t.Fatal("expected root to contain list subcommand")
	}
	if list.CommandLine != "petstore list" {
		t.Fatalf("expected petstore list command line, got %s", list.CommandLine)
	}

	pet := findSubcommand(root, "pet")
	if pet == nil {
		t.Fatal("expected root to contain pet subcommand")
	}
	if pet.CommandLine != "petstore pet" {
		t.Fatalf("expected pet command line petstore pet, got %s", pet.CommandLine)
	}

	store := findSubcommand(root, "store")
	if store == nil {
		t.Fatal("expected root to contain store subcommand")
	}
	if store.CommandLine != "petstore store" {
		t.Fatalf("expected store command line petstore store, got %s", store.CommandLine)
	}

	// 'user' is a derived 'group' command that is not explicitly defined in the document
	user := findSubcommand(root, "user")
	if user == nil {
		t.Fatal("expected root to contain user subcommand")
	}
	if user.CommandLine != "petstore user" {
		t.Fatalf("expected user command line petstore user, got %s", user.CommandLine)
	}
	if user.Kind != spec.CommandKindGroup {
		t.Fatal("expected petstore user command to be a 'group'")
	}

	expectedStoreChildren := []string{"order", "inventory"}
	if got := len(store.Commands); got != len(expectedStoreChildren) {
		t.Fatalf("expected %d store subcommands, got %d", len(expectedStoreChildren), got)
	}
	for _, segment := range expectedStoreChildren {
		child := findSubcommand(store, segment)
		if child == nil {
			t.Fatalf("expected store to contain %q subcommand", segment)
		}
	}

	expectedOrderChildren := []string{"place", "get", "delete"}
	order := findSubcommand(store, "order")
	if order == nil {
		t.Fatal("expected store to contain order subcommand")
	}
	if got := len(order.Commands); got != len(expectedOrderChildren) {
		t.Fatalf("expected %d store order subcommands, got %d", len(expectedOrderChildren), got)
	}
	for _, segment := range expectedOrderChildren {
		child := findSubcommand(order, segment)
		if child == nil {
			t.Fatalf("expected store order to contain %q subcommand", segment)
		}
	}

	expectedUserChildren := []string{"login", "create-with-list", "get", "delete", "create", "logout", "update"}
	if got := len(user.Commands); got != len(expectedUserChildren) {
		t.Fatalf("expected %d user subcommands, got %d", len(expectedUserChildren), got)
	}
	for _, segment := range expectedUserChildren {
		child := findSubcommand(user, segment)
		if child == nil {
			t.Fatalf("expected user to contain %q subcommand", segment)
		}
	}

	expectedPetChildren := []string{
		"add",
		"update",
		"find-by-status",
		"find-by-tags",
		"get",
		"update-form",
		"delete",
		"tag",
		"upload-image",
	}
	if got := len(pet.Commands); got != len(expectedPetChildren) {
		t.Fatalf("expected %d pet subcommands, got %d", len(expectedPetChildren), got)
	}

	for _, segment := range expectedPetChildren {
		child := findSubcommand(pet, segment)
		if child == nil {
			t.Fatalf("expected pet to contain %q subcommand", segment)
		}
		if child.Segment != segment {
			t.Fatalf("expected pet subcommand segment %q, got %q", segment, child.Segment)
		}
		if child.CommandLine != "petstore pet "+segment {
			t.Fatalf("expected command line petstore pet %s, got %s", segment, child.CommandLine)
		}
	}
}

func findSubcommand(parent *spec.CommandItem, segment string) *spec.CommandItem {
	for _, cmd := range parent.Commands {
		if cmd.Segment == segment {
			return cmd
		}
	}
	return nil
}

// The petstore `pet tag` command declares every kind of positional argument: a required one, a
// required variadic one with a minimum, and a passthrough one collected after `--`.
func TestUnmarshalArgumentKinds(t *testing.T) {
	for name, unmarshal := range map[string]func() (*spec.Document, error){
		"yaml": func() (*spec.Document, error) { return codec.UnmarshalYAML(exampleYAML) },
		"json": func() (*spec.Document, error) { return codec.UnmarshalJSON(exampleJSON) },
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := unmarshal()
			if err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			pet := findSubcommand(doc.Commands, "pet")
			if pet == nil {
				t.Fatal("missing pet command")
			}
			tag := findSubcommand(pet, "tag")
			if tag == nil {
				t.Fatal("missing pet tag command")
			}
			if len(tag.Args) != 3 {
				t.Fatalf("expected 3 args, got %d", len(tag.Args))
			}

			id, tags, passthrough := tag.Args[0], tag.Args[1], tag.Args[2]
			if id.Name != "id" || !id.Required || id.Variadic || id.Passthrough {
				t.Errorf("unexpected id arg: %+v", id)
			}
			if tags.Name != "tags" || !tags.Required || !tags.Variadic || tags.MinItems != 1 || tags.Passthrough {
				t.Errorf("unexpected tags arg: %+v", tags)
			}
			if passthrough.Name != "http-arguments" || !passthrough.Passthrough || passthrough.Variadic {
				t.Errorf("unexpected passthrough arg: %+v", passthrough)
			}
		})
	}
}

// A missing `type` on a flag or an argument becomes string, and an argument's default is coerced to
// its declared type the way a flag's is.
func TestUnmarshalYAML_TypeDefaultsAndArgumentDefaults(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: T
  version: 1.0.0
  binary: t
global:
  flags:
    - name: verbose
      type: count
    - name: region
      default: eu
commands:
  t run [flags]:
    args:
      - name: path
        default: ./x.json
      - name: count
        type: integer
        default: 5
      - name: ratio
        type: number
        default: 2
      - name: force
        type: boolean
        default: true
      - name: id
      - name: rest
        variadic: true
    flags:
      - name: output
      - name: level
        default: 3
`))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got := doc.Global.Flags[0].Type; got != spec.TypeCount {
		t.Errorf("count flag type = %q, want it untouched", got)
	}
	if f := doc.Global.Flags[1]; f.Type != spec.TypeString || f.Default != "eu" {
		t.Errorf("global flag without a type = %+v, want type string", f)
	}
	var cmd *spec.CommandItem
	for _, c := range doc.Commands.Commands {
		if c.Segment == "run" {
			cmd = c
		}
	}
	if cmd == nil {
		t.Fatal("command `t run` not found")
	}
	wantArgs := []struct {
		typ string
		def any
	}{
		{spec.TypeString, "./x.json"},
		{spec.TypeInteger, int64(5)},
		{spec.TypeNumber, float64(2)},
		{spec.TypeBoolean, true},
		{spec.TypeString, nil},
		{spec.TypeString, nil},
	}
	for i, want := range wantArgs {
		if got := cmd.Args[i]; got.Type != want.typ || got.Default != want.def {
			t.Errorf("arg %q = type %q default %#v, want type %q default %#v", got.Name, got.Type, got.Default, want.typ, want.def)
		}
	}
	if f := cmd.Flags[0]; f.Type != spec.TypeString {
		t.Errorf("flag without a type = %q, want string", f.Type)
	}
	if f := cmd.Flags[1]; f.Type != spec.TypeString || f.Default != "3" {
		t.Errorf("flag without a type but with a default = type %q default %#v, want type string default \"3\"", f.Type, f.Default)
	}
}

func TestUnmarshalYAML_InvalidArgumentDefaultIsAnError(t *testing.T) {
	_, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: T
  version: 1.0.0
  binary: t
commands:
  t run:
    args:
      - name: count
        type: integer
        default: many
`))
	if err == nil || !strings.Contains(err.Error(), `argument "count"`) {
		t.Fatalf("expected an error naming the argument, got: %v", err)
	}
}

// A command's `passthrough` is the command's last argument in the decoded document (flagged as a
// passthrough) and is written back as the command's `passthrough` declaration, not as an argument.
func TestPassthroughRoundTrip(t *testing.T) {
	const src = `opencliVersion: ` + spec.SchemaVersion + `
info:
  title: T
  version: 1.0.0
  binary: t
commands:
  t run <files> -- <arguments>:
    args:
      - name: files
        variadic: true
    passthrough:
      name: extra
      summary: forwarded
      description: all of it
`
	doc, err := codec.UnmarshalYAML([]byte(src))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	var run *spec.CommandItem
	for _, c := range doc.Commands.Commands {
		if c.Segment == "run" {
			run = c
		}
	}
	if run == nil || len(run.Args) != 2 {
		t.Fatalf("expected `t run` with two arguments, got %+v", run)
	}
	if run.Args[0].Passthrough || !run.Args[1].Passthrough {
		t.Fatalf("expected the passthrough to be the last argument, got %+v", run.Args)
	}
	want := spec.ArgumentItem{Name: "extra", Type: spec.TypeString, Summary: "forwarded", Description: "all of it", Passthrough: true}
	if !reflect.DeepEqual(run.Args[1], want) {
		t.Errorf("passthrough argument = %+v, want %+v", run.Args[1], want)
	}
	if !run.VisiblePassthroughArgs || len(run.PassthroughArgsModifiers) != 2 || run.PassthroughArgsModifiers[1] != "<extra>" {
		t.Errorf("expected the passthrough to be visible with modifiers `-- <extra>`, got %v (visible: %v)", run.PassthroughArgsModifiers, run.VisiblePassthroughArgs)
	}

	for name, marshal := range map[string]func(*spec.Document) ([]byte, error){"yaml": codec.MarshalYAML, "json": codec.MarshalJSON} {
		out, err := marshal(doc)
		if err != nil {
			t.Fatalf("%s: marshal failed: %v", name, err)
		}
		text := string(out)
		if strings.Contains(text, `passthrough: true`) || strings.Contains(text, `"passthrough":true`) {
			t.Errorf("%s: the passthrough must not be written as an argument property:\n%s", name, text)
		}
		var again *spec.Document
		if name == "yaml" {
			again, err = codec.UnmarshalYAML(out)
		} else {
			again, err = codec.UnmarshalJSON(out)
		}
		if err != nil {
			t.Fatalf("%s: unmarshalling the marshalled document failed: %v\n%s", name, err, text)
		}
		var run2 *spec.CommandItem
		for _, c := range again.Commands.Commands {
			if c.Segment == "run" {
				run2 = c
			}
		}
		if run2 == nil || len(run2.Args) != 2 || !reflect.DeepEqual(run2.Args[1], want) {
			t.Errorf("%s: round trip lost the passthrough: %+v", name, run2)
		}
	}
}

// A default that cannot be represented as the declared type is a decode error that names the flag.
func TestUnmarshalYAML_InvalidFlagDefaults(t *testing.T) {
	for name, tt := range map[string]struct{ flag, wantErr string }{
		"string list element":  {"type: string\n        variadic: true\n        default: [a, {b: c}]", "non-string element"},
		"string scalar":        {"type: string\n        default: {b: c}", "non-string default"},
		"integer list element": {"type: integer\n        variadic: true\n        default: [1, x]", "non-integer element"},
		"integer scalar":       {"type: integer\n        default: x", "invalid integer default"},
		"number list element":  {"type: number\n        variadic: true\n        default: [1.5, x]", "non-numeric element"},
		"number scalar":        {"type: number\n        default: x", "invalid number default"},
		"boolean list element": {"type: boolean\n        variadic: true\n        default: [true, x]", "non-boolean element"},
		"boolean scalar":       {"type: boolean\n        default: x", "invalid boolean default"},
	} {
		_, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: T
  version: 1.0.0
  binary: t
commands:
  t run [flags]:
    flags:
      - name: level
        ` + tt.flag + `
`))
		if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), `flag "level"`) {
			t.Errorf("%s: expected an error mentioning flag \"level\" and %q, got: %v", name, tt.wantErr, err)
		}
	}
}

// Default coercion accepts the lists and scalars decoders produce for every type.
func TestUnmarshalYAML_FlagDefaultLists(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: T
  version: 1.0.0
  binary: t
commands:
  t run [flags]:
    flags:
      - {name: names, type: string, variadic: true, default: [a, b]}
      - {name: ids, type: integer, variadic: true, default: [1, 2]}
      - {name: ratios, type: number, variadic: true, default: [1.5, 2]}
      - {name: switches, type: boolean, variadic: true, default: [true, false]}
`))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	var run *spec.CommandItem
	for _, c := range doc.Commands.Commands {
		if c.Segment == "run" {
			run = c
		}
	}
	want := []any{[]string{"a", "b"}, []int64{1, 2}, []float64{1.5, 2}, []bool{true, false}}
	for i, w := range want {
		if !reflect.DeepEqual(run.Flags[i].Default, w) {
			t.Errorf("flag %q default = %#v, want %#v", run.Flags[i].Name, run.Flags[i].Default, w)
		}
	}
}

// Hidden arguments do not make a command's arguments visible; the passthrough is tracked separately.
func TestUnmarshalYAML_HiddenArgumentsAreNotVisible(t *testing.T) {
	doc, err := codec.UnmarshalYAML([]byte(`opencliVersion: ` + spec.SchemaVersion + `
info:
  title: T
  version: 1.0.0
  binary: t
commands:
  t run:
    args:
      - name: secret
        hidden: true
`))
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	var run *spec.CommandItem
	for _, c := range doc.Commands.Commands {
		if c.Segment == "run" {
			run = c
		}
	}
	if run.VisibleArgs || run.VisiblePassthroughArgs || len(run.ArgsModifiers) != 0 {
		t.Errorf("a hidden argument must not be visible: %+v", run)
	}
}
