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
const secondCustomHelpMessage = "second custom help output"

type helpOverrideActions struct {
	*Actions
	streams gencli.IOStreams
	message string
}

func (a helpOverrideActions) HelpFunc(*spec.CommandItem) {
	fmt.Fprintln(a.streams.Out(), a.message)
}

func (a helpOverrideActions) IOStreams() gencli.IOStreams {
	return a.streams
}

var _ gencli.ActionsInterface = helpOverrideActions{}

func TestGeneratedUrfaveHelpUsesCommandSpecificHelpFunc(t *testing.T) {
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

	firstStreams, _, firstOut, _ := gencli.TestIOS()
	firstActions := helpOverrideActions{
		Actions: NewActions("test"),
		streams: firstStreams,
		message: customHelpMessage,
	}

	firstRootCmd := gencli.NewCmdPetstore(firstActions)

	secondStreams, _, secondOut, _ := gencli.TestIOS()
	secondActions := helpOverrideActions{
		Actions: NewActions("test"),
		streams: secondStreams,
		message: secondCustomHelpMessage,
	}
	secondRootCmd := gencli.NewCmdPetstore(secondActions)

	if err := firstRootCmd.Run(context.Background(), []string{"petstore", "pet", "add", "--help"}); err != nil {
		t.Fatalf("executing help command failed: %v", err)
	}
	if got := strings.TrimSpace(firstOut.String()); got != customHelpMessage {
		t.Fatalf("first command: expected help output %q, got %q", customHelpMessage, got)
	}

	if err := secondRootCmd.Run(context.Background(), []string{"petstore", "pet", "add", "--help"}); err != nil {
		t.Fatalf("executing second help command failed: %v", err)
	}
	if got := strings.TrimSpace(secondOut.String()); got != secondCustomHelpMessage {
		t.Fatalf("second command: expected help output %q, got %q", secondCustomHelpMessage, got)
	}
}
