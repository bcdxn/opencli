package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"petstorecli/internal/gencli"
)

const customHelpMessage = "custom help output"

type helpOverrideActions struct {
	*Actions
	streams gencli.IOStreams
}

func (a helpOverrideActions) HelpFunc(*spec.CommandItem) {
	fmt.Fprintln(a.streams.Out(), customHelpMessage)
}

func (a helpOverrideActions) IOStreams() gencli.IOStreams {
	return a.streams
}

var _ gencli.ActionsInterface = helpOverrideActions{}

func TestGeneratedCobraHelpUsesCustomHelpFunc(t *testing.T) {
	streams, _, out, _ := gencli.TestIOS()
	actions := helpOverrideActions{
		Actions: NewActions("test"),
		streams: streams,
	}

	cmd := gencli.NewCmdPetstore(actions)
	cmd.SetArgs([]string{"pet", "add", "--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("executing help command failed: %v", err)
	}

	if got := strings.TrimSpace(out.String()); got != customHelpMessage {
		t.Fatalf("expected custom help output %q, got %q", customHelpMessage, got)
	}
}
