package cli

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/urfave/cli/v3"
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

func TestGeneratedUrfaveHelpUsesCustomHelpFunc(t *testing.T) {
	originalHelpPrinter := cli.HelpPrinter
	originalRootCommandHelpTemplate := cli.RootCommandHelpTemplate
	originalCommandHelpTemplate := cli.CommandHelpTemplate
	originalSubcommandHelpTemplate := cli.SubcommandHelpTemplate
	t.Cleanup(func() {
		cli.HelpPrinter = originalHelpPrinter
		cli.RootCommandHelpTemplate = originalRootCommandHelpTemplate
		cli.CommandHelpTemplate = originalCommandHelpTemplate
		cli.SubcommandHelpTemplate = originalSubcommandHelpTemplate
	})

	streams, _, out, _ := gencli.TestIOS()
	actions := helpOverrideActions{
		Actions: NewActions("test"),
		streams: streams,
	}

	rootCmd := gencli.NewCmdPetstore(actions)
	if err := rootCmd.Run(context.Background(), []string{"petstore", "pet", "add", "--help"}); err != nil {
		t.Fatalf("executing help command failed: %v", err)
	}

	if got := strings.TrimSpace(out.String()); got != customHelpMessage {
		t.Fatalf("expected custom help output %q, got %q", customHelpMessage, got)
	}
}
