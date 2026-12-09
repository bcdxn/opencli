import { ActionsInterface } from "./gencli/actions";
import {
  PetstoreListArgs,
  PetstorePetAddArgs,
  PetstorePetAddFlags,
  PetstorePetUpdateArgs,
  PetstorePetUpdateFlags,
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
} from "./gencli/params";
import { defaultHelpFn, defaultUsageFn } from "./gencli/help";
import { CommandPrintData } from "./gencli/types";

export class Actions implements ActionsInterface {
  async PetstoreList(args: PetstoreListArgs): Promise<void> {
    console.log("petstore list invoked");
  }

  async PetstorePetAdd(
    args: PetstorePetAddArgs,
    flags: PetstorePetAddFlags,
  ): Promise<void> {
    console.log("petstore pet add invoked");
  }

  async PetstorePetUpdate(
    args: PetstorePetUpdateArgs,
    flags: PetstorePetUpdateFlags,
  ): Promise<void> {
    console.log("petstore pet update invoked");
  }

  async PetstorePetFindByStatus(
    flags: PetstorePetFindByStatusFlags,
  ): Promise<void> {
    console.log("petstore pet find-by-status invoked");
  }

  async PetstorePetFindByTags(
    flags: PetstorePetFindByTagsFlags,
  ): Promise<void> {
    console.log("petstore pet find-by-tags invoked");
  }

  async PetstorePetGet(flags: PetstorePetGetFlags): Promise<void> {
    console.log("petstore pet get invoked");
  }

  async PetstorePetUpdateForm(
    flags: PetstorePetUpdateFormFlags,
  ): Promise<void> {
    console.log("petstore pet update-form invoked");
  }

  async PetstorePetDelete(flags: PetstorePetDeleteFlags): Promise<void> {
    console.log("petstore pet delete invoked");
  }

  async PetstorePetUploadImage(
    args: PetstorePetUploadImageArgs,
    flags: PetstorePetUploadImageFlags,
  ): Promise<void> {
    console.log("petstore pet upload-image invoked");
  }

  async PetstoreStoreInventory(): Promise<void> {
    console.log("petstore store inventory invoked");
  }

  async PetstoreStoreOrderPlace(
    args: PetstoreStoreOrderPlaceArgs,
    flags: PetstoreStoreOrderPlaceFlags,
  ): Promise<void> {
    console.log("petstore store order place invoked");
  }

  async PetstoreStoreOrderGet(
    flags: PetstoreStoreOrderGetFlags,
  ): Promise<void> {
    console.log("petstore store order get invoked");
  }

  async PetstoreStoreOrderDelete(
    args: PetstoreStoreOrderDeleteArgs,
  ): Promise<void> {
    console.log("petstore store order delete invoked");
  }

  async PetstoreUserCreate(
    args: PetstoreUserCreateArgs,
    flags: PetstoreUserCreateFlags,
  ): Promise<void> {
    console.log("petstore user create invoked");
  }

  async PetstoreUserCreateWithList(
    args: PetstoreUserCreateWithListArgs,
  ): Promise<void> {
    console.log("petstore user create-with-list invoked");
  }

  async PetstoreUserLogin(flags: PetstoreUserLoginFlags): Promise<void> {
    console.log("petstore user login invoked");
  }

  async PetstoreUserLogout(): Promise<void> {
    console.log("petstore user logout invoked");
  }

  async PetstoreUserGet(flags: PetstoreUserGetFlags): Promise<void> {
    console.log("petstore user get invoked");
  }

  async PetstoreUserUpdate(flags: PetstoreUserUpdateFlags): Promise<void> {
    console.log("petstore user update invoked");
  }

  async PetstoreUserDelete(flags: PetstoreUserDeleteFlags): Promise<void> {
    console.log("petstore user delete invoked");
  }

  help(cmd: CommandPrintData): void {
    defaultHelpFn(cmd);
  }

  usage(cmd: CommandPrintData): void {
    defaultUsageFn(cmd);
  }
}
