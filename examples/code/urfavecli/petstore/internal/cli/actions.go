package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bcdxn/opencli/spec"
	"petstorecli/internal/gencli"
)

var _ gencli.ActionsInterface = (*Actions)(nil)

func NewActions(version string) *Actions {
	return &Actions{
		IOS:     gencli.DefaultIOS(),
		version: version,
	}
}

type Actions struct {
	IOS     gencli.IOStreams
	version string
}

// printList prints a list of values as JSON on one line, e.g. `tags: ["a","b"]`. Nothing is printed for
// an empty list.
func (a Actions) printList(label string, values []string) {
	if len(values) == 0 {
		return
	}
	encoded, _ := json.Marshal(values)
	fmt.Fprintf(a.IOS.Out(), "%s: %s\n", label, encoded)
}

// invoked reports that a command ran. It demonstrates the global, count-typed `--verbose` flag:
// every repetition of -v (or --verbose) raises the verbosity the action observes.
func (a Actions) invoked(ctx context.Context, command string) {
	out := a.IOS.Out()
	fmt.Fprintf(out, "%s invoked\n", command)

	verbosity := gencli.GlobalFlagsFromContext(ctx).Verbose
	if verbosity >= 1 {
		fmt.Fprintf(out, "verbosity: %d\n", verbosity)
	}
	if verbosity >= 2 {
		fmt.Fprintln(out, "request details enabled")
	}
	if verbosity >= 3 {
		fmt.Fprintln(out, "request and response bodies enabled")
	}

	// The global, repeatable `--include` flag has a generated []PetstoreInclude type.
	if include := gencli.GlobalFlagsFromContext(ctx).Include; len(include) > 0 {
		values := make([]string, 0, len(include))
		for _, v := range include {
			values = append(values, string(v))
		}
		fmt.Fprintf(out, "include: %s\n", strings.Join(values, ","))
	}
}

func (a Actions) PetstoreList(ctx context.Context, args gencli.PetstoreListArgs) error {
	a.invoked(ctx, "petstore list")
	// Everything after `--`, untouched: `petstore list -- --foo 007` => ["--foo" "007"]
	a.printList("passthrough", args.HttpArguments)
	return nil
}

func (a Actions) PetstorePetAdd(ctx context.Context, args gencli.PetstorePetAddArgs, flags gencli.PetstorePetAddFlags) error {
	a.invoked(ctx, "petstore pet add")
	if args.PathToReqBody != "" {
		fmt.Fprintf(a.IOS.Out(), "path-to-req-body: %s\n", args.PathToReqBody)
	}
	return nil
}

// PetstorePetTag shows every kind of positional argument: a required one (id), a variadic one that
// collects every remaining value (tags) and a passthrough one that collects whatever follows `--`.
func (a Actions) PetstorePetTag(ctx context.Context, args gencli.PetstorePetTagArgs) error {
	a.invoked(ctx, "petstore pet tag")
	fmt.Fprintf(a.IOS.Out(), "id: %s\n", args.Id)
	a.printList("tags", args.Tags)
	a.printList("passthrough", args.HttpArguments)
	return nil
}

func (a Actions) PetstorePetUpdate(ctx context.Context, args gencli.PetstorePetUpdateArgs, flags gencli.PetstorePetUpdateFlags) error {
	a.invoked(ctx, "petstore pet update")
	return nil
}

// The `limit` argument is an integer, so it arrives as an int64 (10 when it is left out).
func (a Actions) PetstorePetFindByStatus(ctx context.Context, args gencli.PetstorePetFindByStatusArgs, flags gencli.PetstorePetFindByStatusFlags) error {
	a.invoked(ctx, "petstore pet find-by-status")
	fmt.Fprintf(a.IOS.Out(), "limit: %d\n", args.Limit)
	return nil
}

func (a Actions) PetstorePetFindByTags(ctx context.Context, flags gencli.PetstorePetFindByTagsFlags) error {
	a.invoked(ctx, "petstore pet find-by-tags")
	// --page-size only accepts the integer choices 10, 25 and 50, so it is an int64 (0 when not given).
	if flags.PageSize != 0 {
		fmt.Fprintf(a.IOS.Out(), "page-size: %d\n", flags.PageSize)
	}
	return nil
}

func (a Actions) PetstorePetGet(ctx context.Context, flags gencli.PetstorePetGetFlags) error {
	a.invoked(ctx, "petstore pet get")
	// The example has no real API behind it, so a few IDs stand in for the failures a real call could
	// hit. Each returns one of the exit codes the spec names under `global.exitCodes`.
	switch {
	case flags.Id <= 0:
		return &gencli.CLIError{Code: gencli.ExitCodeInvalidPetId, Message: "the pet ID must be a positive integer", UsageFunc: noUsage}
	case flags.Id == 404:
		return &gencli.CLIError{Code: gencli.ExitCodePetNotFound, Message: "no pet exists with ID 404", UsageFunc: noUsage}
	case flags.Id == 429:
		return &gencli.CLIError{Code: gencli.ExitCodeRateLimited, Message: "rate limit exceeded; retry later", UsageFunc: noUsage}
	}
	return nil
}

// noUsage is the usage function for errors that print no usage: the command line was fine, so the
// usage would not help.
func noUsage() error { return nil }

func (a Actions) PetstorePetUpdateForm(ctx context.Context, flags gencli.PetstorePetUpdateFormFlags) error {
	a.invoked(ctx, "petstore pet update-form")
	return nil
}

func (a Actions) PetstorePetDelete(ctx context.Context, flags gencli.PetstorePetDeleteFlags) error {
	a.invoked(ctx, "petstore pet delete")
	return nil
}

func (a Actions) PetstorePetUploadImage(ctx context.Context, args gencli.PetstorePetUploadImageArgs, flags gencli.PetstorePetUploadImageFlags) error {
	a.invoked(ctx, "petstore pet upload-image")
	return nil
}

func (a Actions) PetstoreStoreInventory(ctx context.Context) error {
	a.invoked(ctx, "petstore store inventory")
	return nil
}

func (a Actions) PetstoreStoreOrderPlace(ctx context.Context, args gencli.PetstoreStoreOrderPlaceArgs, flags gencli.PetstoreStoreOrderPlaceFlags) error {
	a.invoked(ctx, "petstore store order place")
	return nil
}

func (a Actions) PetstoreStoreOrderGet(ctx context.Context, flags gencli.PetstoreStoreOrderGetFlags) error {
	a.invoked(ctx, "petstore store order get")
	return nil
}

// The `id` argument is an integer, so it arrives as an int64 and is printed as a number.
func (a Actions) PetstoreStoreOrderDelete(ctx context.Context, args gencli.PetstoreStoreOrderDeleteArgs) error {
	a.invoked(ctx, "petstore store order delete")
	fmt.Fprintf(a.IOS.Out(), "id: %d\n", args.Id)
	return nil
}

func (a Actions) PetstoreUserCreate(ctx context.Context, args gencli.PetstoreUserCreateArgs, flags gencli.PetstoreUserCreateFlags) error {
	a.invoked(ctx, "petstore user create")
	return nil
}

func (a Actions) PetstoreUserCreateWithList(ctx context.Context, args gencli.PetstoreUserCreateWithListArgs) error {
	a.invoked(ctx, "petstore user create-with-list")
	return nil
}

func (a Actions) PetstoreUserLogin(ctx context.Context, flags gencli.PetstoreUserLoginFlags) error {
	a.invoked(ctx, "petstore user login")
	return nil
}

func (a Actions) PetstoreUserLogout(ctx context.Context) error {
	a.invoked(ctx, "petstore user logout")
	return nil
}

func (a Actions) PetstoreUserGet(ctx context.Context, flags gencli.PetstoreUserGetFlags) error {
	a.invoked(ctx, "petstore user get")
	return nil
}

func (a Actions) PetstoreUserUpdate(ctx context.Context, flags gencli.PetstoreUserUpdateFlags) error {
	a.invoked(ctx, "petstore user update")
	return nil
}

func (a Actions) PetstoreUserDelete(ctx context.Context, flags gencli.PetstoreUserDeleteFlags) error {
	a.invoked(ctx, "petstore user delete")
	return nil
}

func (a Actions) HelpFunc(cmd *spec.CommandItem) {
	gencli.DefaultHelpFunc(a, cmd)
}

func (a Actions) UsageFunc(cmd *spec.CommandItem) error {
	return gencli.DefaultUsageFunc(a, cmd)
}

func (a Actions) IOStreams() gencli.IOStreams {
	return a.IOS
}

func (a Actions) Version() string {
	return a.version
}
