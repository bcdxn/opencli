import { ActionsInterface } from "./gencli/actions.gen";
import { CliError, ExitCode } from "./gencli/errors.gen";
import { getGlobalFlags } from "./gencli/params.gen";
import {
  PetstoreListArgs,
  PetstorePetAddArgs,
  PetstorePetAddFlags,
  PetstorePetTagArgs,
  PetstorePetUpdateArgs,
  PetstorePetUpdateFlags,
  PetstorePetFindByStatusArgs,
  PetstorePetFindByStatusFlags,
  PetstorePetFindByTagsFlags,
  PetstorePetGetFlags,
  PetstorePetUpdateFormFlags,
  PetstorePetDeleteFlags,
  PetstorePetUploadImageArgs,
  PetstorePetUploadImageFlags,
  PetstoreStoreOrderPlaceArgs,
  PetstoreStoreOrderPlaceFlags,
  PetstoreStoreOrderGetFlags,
  PetstoreStoreOrderDeleteArgs,
  PetstoreUserCreateArgs,
  PetstoreUserCreateFlags,
  PetstoreUserCreateWithListArgs,
  PetstoreUserLoginFlags,
  PetstoreUserGetFlags,
  PetstoreUserUpdateFlags,
  PetstoreUserDeleteFlags,
} from "./gencli/params.gen";
import { defaultHelpFn, defaultUsageFn } from "./gencli/help.gen";
import { CommandPrintData } from "./gencli/types.gen";

export class Actions implements ActionsInterface {
  // printList prints a list of values as JSON on one line, e.g. `tags: ["a","b"]`. Nothing is printed
  // for an empty list.
  private printList(label: string, values: string[]): void {
    if (values.length > 0) console.log(`${label}: ${JSON.stringify(values)}`);
  }

  // invoked reports that a command ran. It demonstrates the global, count-typed `--verbose` flag:
  // every repetition of -v (or --verbose) raises the verbosity the action observes.
  private invoked(command: string): void {
    console.log(`${command} invoked`);

    const verbosity = getGlobalFlags().verbose ?? 0;
    if (verbosity >= 1) console.log(`verbosity: ${verbosity}`);
    if (verbosity >= 2) console.log("request details enabled");
    if (verbosity >= 3) console.log("request and response bodies enabled");

    // The global, repeatable `--include` flag is a list of the generated PetstoreInclude enum.
    const include = getGlobalFlags().include;
    if (include && include.length > 0) console.log(`include: ${include.join(",")}`);
  }

  async PetstoreList(args: PetstoreListArgs): Promise<void> {
    this.invoked("petstore list");
    // Everything after `--`, untouched: `petstore list -- --foo 007` => ["--foo", "007"]
    this.printList("passthrough", args.httpArguments);
  }

  async PetstorePetAdd(
    args: PetstorePetAddArgs,
    flags: PetstorePetAddFlags,
  ): Promise<void> {
    this.invoked("petstore pet add");
    if (args.pathToReqBody) console.log(`path-to-req-body: ${args.pathToReqBody}`);
  }

  // PetstorePetTag shows every kind of positional argument: a required one (id), a variadic one that
  // collects every remaining value (tags) and a passthrough one that collects whatever follows `--`.
  async PetstorePetTag(args: PetstorePetTagArgs): Promise<void> {
    this.invoked("petstore pet tag");
    console.log(`id: ${args.id}`);
    this.printList("tags", args.tags);
    this.printList("passthrough", args.httpArguments);
  }

  async PetstorePetUpdate(
    args: PetstorePetUpdateArgs,
    flags: PetstorePetUpdateFlags,
  ): Promise<void> {
    this.invoked("petstore pet update");
  }

  // The `limit` argument is an integer, so it arrives as a number (10 when it is left out).
  async PetstorePetFindByStatus(
    args: PetstorePetFindByStatusArgs,
    flags: PetstorePetFindByStatusFlags,
  ): Promise<void> {
    this.invoked("petstore pet find-by-status");
    console.log(`limit: ${args.limit}`);
  }

  async PetstorePetFindByTags(
    flags: PetstorePetFindByTagsFlags,
  ): Promise<void> {
    this.invoked("petstore pet find-by-tags");
    // --page-size only accepts the integer choices 10, 25 and 50, so it is a number.
    if (flags.pageSize !== undefined) console.log(`page-size: ${flags.pageSize}`);
  }

  async PetstorePetGet(flags: PetstorePetGetFlags): Promise<void> {
    this.invoked("petstore pet get");
    // The example has no real API behind it, so a few IDs stand in for the failures a real call could
    // hit. Each throws one of the exit codes the spec names under `global.exitCodes`.
    const noUsage = () => {};
    // --id is required, but it can also come from $PETSTORE_PET_ID, so its type includes `undefined`;
    // the generated handler has already rejected a missing value by the time this runs.
    const id = flags.id as number;
    if (id <= 0) {
      throw new CliError("the pet ID must be a positive integer", ExitCode.InvalidPetId, noUsage);
    }
    if (id === 404) {
      throw new CliError("no pet exists with ID 404", ExitCode.PetNotFound, noUsage);
    }
    if (id === 429) {
      throw new CliError("rate limit exceeded; retry later", ExitCode.RateLimited, noUsage);
    }
  }

  async PetstorePetUpdateForm(
    flags: PetstorePetUpdateFormFlags,
  ): Promise<void> {
    this.invoked("petstore pet update-form");
  }

  async PetstorePetDelete(flags: PetstorePetDeleteFlags): Promise<void> {
    this.invoked("petstore pet delete");
  }

  async PetstorePetUploadImage(
    args: PetstorePetUploadImageArgs,
    flags: PetstorePetUploadImageFlags,
  ): Promise<void> {
    this.invoked("petstore pet upload-image");
  }

  async PetstoreStoreInventory(): Promise<void> {
    this.invoked("petstore store inventory");
  }

  async PetstoreStoreOrderPlace(
    args: PetstoreStoreOrderPlaceArgs,
    flags: PetstoreStoreOrderPlaceFlags,
  ): Promise<void> {
    this.invoked("petstore store order place");
  }

  async PetstoreStoreOrderGet(
    flags: PetstoreStoreOrderGetFlags,
  ): Promise<void> {
    this.invoked("petstore store order get");
  }

  async PetstoreStoreOrderDelete(
    args: PetstoreStoreOrderDeleteArgs,
  ): Promise<void> {
    this.invoked("petstore store order delete");
    console.log(`id: ${args.id}`);
  }

  async PetstoreUserCreate(
    args: PetstoreUserCreateArgs,
    flags: PetstoreUserCreateFlags,
  ): Promise<void> {
    this.invoked("petstore user create");
  }

  async PetstoreUserCreateWithList(
    args: PetstoreUserCreateWithListArgs,
  ): Promise<void> {
    this.invoked("petstore user create-with-list");
  }

  async PetstoreUserLogin(flags: PetstoreUserLoginFlags): Promise<void> {
    this.invoked("petstore user login");
  }

  async PetstoreUserLogout(): Promise<void> {
    this.invoked("petstore user logout");
  }

  async PetstoreUserGet(flags: PetstoreUserGetFlags): Promise<void> {
    this.invoked("petstore user get");
  }

  async PetstoreUserUpdate(flags: PetstoreUserUpdateFlags): Promise<void> {
    this.invoked("petstore user update");
  }

  async PetstoreUserDelete(flags: PetstoreUserDeleteFlags): Promise<void> {
    this.invoked("petstore user delete");
  }

  help(cmd: CommandPrintData): void {
    defaultHelpFn(cmd);
  }

  usage(cmd: CommandPrintData): void {
    defaultUsageFn(cmd);
  }
}
