package codegen

import (
	"github.com/bcdxn/opencli/gen/internal/naming"
	"github.com/bcdxn/opencli/spec"
)

// ProgramData is what every generator's support-file templates need to know about the CLI as a
// whole. Each generator embeds it and adds its own flag and command entries.
type ProgramData struct {
	ModuleVersion string
	Binary        string
	BinaryPascal  string
	ExitCodes     []spec.ExitCode
	ExitCodeVals  ExitCodeValues
	// SpecGlobalFlags are the global flags that help documents.
	SpecGlobalFlags []SpecFlagEntry
	// Config file paths from global.config (only formats that are declared)
	ConfigJSON string
	ConfigTOML string
	ConfigYAML string
	// HasAltSources is true if any flag declares an alternative source, which requires emitting the
	// generated config file and loading the configuration at startup.
	HasAltSources bool
	// HasFileAltSource is true if any flag declares a $FILE alternative source, which requires the
	// generated config code to import a JSONPath library.
	HasFileAltSource bool
}

// NewProgramData reads the program data from the document. HasAltSources and HasFileAltSource are
// left for the generator to set, once it has built all of its flag entries (see AddAltSources). It
// fails if the document's exit codes collide.
func NewProgramData(doc *spec.Document, opts *Options) (ProgramData, error) {
	exitCodes, exitCodeVals, err := ResolveExitCodes(doc)
	if err != nil {
		return ProgramData{}, err
	}
	data := ProgramData{
		ModuleVersion:   opts.ModuleVersion,
		Binary:          doc.Info.Binary,
		BinaryPascal:    naming.ToPascalCase(doc.Info.Binary),
		ExitCodes:       exitCodes,
		ExitCodeVals:    exitCodeVals,
		SpecGlobalFlags: SpecGlobalFlagEntries(doc, NewSpecFlagEntry),
	}
	if doc.Global != nil {
		data.ConfigJSON = doc.Global.Config.JSON
		data.ConfigTOML = doc.Global.Config.TOML
		data.ConfigYAML = doc.Global.Config.YAML
	}
	return data, nil
}

// AddAltSources records the alternative sources of one flag.
func (p *ProgramData) AddAltSources(sources []spec.AlternativeSource) {
	for _, src := range sources {
		p.HasAltSources = true
		if src.Type == "$FILE" {
			p.HasFileAltSource = true
		}
	}
}
