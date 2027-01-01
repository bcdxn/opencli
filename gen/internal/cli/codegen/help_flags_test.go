package codegen

import (
	"reflect"
	"testing"

	"github.com/bcdxn/opencli/spec"
)

var (
	envSource  = spec.AlternativeSource{Type: "$ENV", Property: "REPRO_TOKEN"}
	fileSource = spec.AlternativeSource{Type: "$FILE", Property: "$.auth.token"}
)

func TestHelpFlagNotes(t *testing.T) {
	for _, tt := range []struct {
		name string
		flag spec.FlagItem
		want string
	}{
		{"nothing to note", spec.FlagItem{}, ""},
		{"required", spec.FlagItem{Required: true}, "(required)"},
		{"required but defaulted", spec.FlagItem{Required: true, Default: 8080}, ""},
		{"env source", spec.FlagItem{AltSources: []spec.AlternativeSource{envSource}}, "[env: REPRO_TOKEN]"},
		{
			"required with env and file sources",
			spec.FlagItem{Required: true, AltSources: []spec.AlternativeSource{envSource, fileSource}},
			"(required) [env: REPRO_TOKEN, file: $.auth.token]",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := helpFlagNotes(tt.flag); got != tt.want {
				t.Errorf("helpFlagNotes() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSpecGlobalFlagEntries(t *testing.T) {
	names := func(entries []SpecFlagEntry) []string {
		var out []string
		for _, e := range entries {
			out = append(out, e.Name)
		}
		return out
	}
	newEntry := func(f spec.FlagItem) SpecFlagEntry { return SpecFlagEntry{Name: f.Name} }

	t.Run("no global section", func(t *testing.T) {
		if got := SpecGlobalFlagEntries(&spec.Document{}, newEntry); got != nil {
			t.Errorf("expected nil, got %v", got)
		}
	})

	t.Run("help, version and hidden flags are left out", func(t *testing.T) {
		doc := &spec.Document{Global: &spec.Global{Flags: []spec.FlagItem{
			{Name: "help"}, {Name: "version"}, {Name: "secret", Hidden: true}, {Name: "token"}, {Name: "verbose"},
		}}}
		want := []string{"token", "verbose"}
		if got := names(SpecGlobalFlagEntries(doc, newEntry)); !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

// The spec data of a flag carries `required`, the alternative sources and the raw default into the
// generated help, and the notes yargs help shows are derived from it.
func TestSpecFlagEntryCarriesRequiredAndAltSources(t *testing.T) {
	flag := spec.FlagItem{
		Name:       "token",
		Type:       "string",
		Required:   true,
		AltSources: []spec.AlternativeSource{envSource},
	}
	entry := NewSpecFlagEntry(flag)
	if entry.Name != "token" || entry.Type != "string" || entry.Default != nil {
		t.Errorf("unexpected entry %+v", entry)
	}
	if !entry.Required || !reflect.DeepEqual(entry.AltSources, flag.AltSources) {
		t.Errorf("expected Required and AltSources to be carried, got %+v", entry)
	}
	if want := "(required) [env: REPRO_TOKEN]"; SpecFlagNotes(entry) != want {
		t.Errorf("specFlagNotes() = %q, want %q", SpecFlagNotes(entry), want)
	}

	flag.Default = "x"
	entry = NewSpecFlagEntry(flag)
	if entry.Default != "x" {
		t.Errorf("the default must be carried raw, got %#v", entry.Default)
	}
	if want := "[env: REPRO_TOKEN]"; SpecFlagNotes(entry) != want {
		t.Errorf("a flag with a default is never required, got %q, want %q", SpecFlagNotes(entry), want)
	}
}
