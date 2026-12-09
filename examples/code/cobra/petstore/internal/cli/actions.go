package cli

import (
	"context"
	"fmt"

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

func (a Actions) PetstoreList(ctx context.Context, args gencli.PetstoreListArgs) error {
	fmt.Println("petstore list invoked")
	return nil
}

func (a Actions) PetstorePetAdd(ctx context.Context, args gencli.PetstorePetAddArgs, flags gencli.PetstorePetAddFlags) error {
	fmt.Println("petstore pet add invoked")
	return nil
}

func (a Actions) PetstorePetUpdate(ctx context.Context, args gencli.PetstorePetUpdateArgs, flags gencli.PetstorePetUpdateFlags) error {
	fmt.Println("petstore pet update invoked")
	return nil
}

func (a Actions) PetstorePetFindByStatus(ctx context.Context, flags gencli.PetstorePetFindByStatusFlags) error {
	fmt.Println("petstore pet find-by-status invoked")
	return nil
}

func (a Actions) PetstorePetFindByTags(ctx context.Context, flags gencli.PetstorePetFindByTagsFlags) error {
	fmt.Println("petstore pet find-by-tags invoked")
	return nil
}

func (a Actions) PetstorePetGet(ctx context.Context, flags gencli.PetstorePetGetFlags) error {
	fmt.Println("petstore pet get invoked")
	return nil
}

func (a Actions) PetstorePetUpdateForm(ctx context.Context, flags gencli.PetstorePetUpdateFormFlags) error {
	fmt.Println("petstore pet update-form invoked")
	return nil
}

func (a Actions) PetstorePetDelete(ctx context.Context, flags gencli.PetstorePetDeleteFlags) error {
	fmt.Println("petstore pet delete invoked")
	return nil
}

func (a Actions) PetstorePetUploadImage(ctx context.Context, args gencli.PetstorePetUploadImageArgs, flags gencli.PetstorePetUploadImageFlags) error {
	fmt.Println("petstore pet upload-image invoked")
	return nil
}

func (a Actions) PetstoreStoreInventory(ctx context.Context) error {
	fmt.Println("petstore store inventory invoked")
	return nil
}

func (a Actions) PetstoreStoreOrderPlace(ctx context.Context, args gencli.PetstoreStoreOrderPlaceArgs, flags gencli.PetstoreStoreOrderPlaceFlags) error {
	fmt.Println("petstore store order place invoked")
	return nil
}

func (a Actions) PetstoreStoreOrderGet(ctx context.Context, flags gencli.PetstoreStoreOrderGetFlags) error {
	fmt.Println("petstore store order get invoked")
	return nil
}

func (a Actions) PetstoreStoreOrderDelete(ctx context.Context, args gencli.PetstoreStoreOrderDeleteArgs) error {
	fmt.Println("petstore store order delete invoked")
	return nil
}

func (a Actions) PetstoreUserCreate(ctx context.Context, args gencli.PetstoreUserCreateArgs, flags gencli.PetstoreUserCreateFlags) error {
	fmt.Println("petstore user create invoked")
	return nil
}

func (a Actions) PetstoreUserCreateWithList(ctx context.Context, args gencli.PetstoreUserCreateWithListArgs) error {
	fmt.Println("petstore user create-with-list invoked")
	return nil
}

func (a Actions) PetstoreUserLogin(ctx context.Context, flags gencli.PetstoreUserLoginFlags) error {
	fmt.Println("petstore user login invoked")
	return nil
}

func (a Actions) PetstoreUserLogout(ctx context.Context) error {
	fmt.Println("petstore user logout invoked")
	return nil
}

func (a Actions) PetstoreUserGet(ctx context.Context, flags gencli.PetstoreUserGetFlags) error {
	fmt.Println("petstore user get invoked")
	return nil
}

func (a Actions) PetstoreUserUpdate(ctx context.Context, flags gencli.PetstoreUserUpdateFlags) error {
	fmt.Println("petstore user update invoked")
	return nil
}

func (a Actions) PetstoreUserDelete(ctx context.Context, flags gencli.PetstoreUserDeleteFlags) error {
	fmt.Println("petstore user delete invoked")
	return nil
}

func (a Actions) HelpFunc(cmd *spec.CommandItem) {
	gencli.DefaultHelpFunc(a, cmd)
}

func (a Actions) UsageFunc(cmd *spec.CommandItem) error {
	return gencli.DefaultUsageFunc(a, cmd)
}

func (a Actions) IOStreams() gencli.IOStreams {
	return gencli.DefaultIOS()
}

func (a Actions) Version() string {
	return a.version
}
