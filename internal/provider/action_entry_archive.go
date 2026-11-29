package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
)

type (
	entryArchiveAction   struct{ configuredAction }
	entryUnarchiveAction struct{ configuredAction }
)

//nolint:ireturn
func NewEntryArchiveAction() action.Action { return &entryArchiveAction{} }

//nolint:ireturn
func NewEntryUnarchiveAction() action.Action { return &entryUnarchiveAction{} }

func (*entryArchiveAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_entry_archive"
}

func (*entryUnarchiveAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_entry_unarchive"
}

func (*entryArchiveAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Archives an unpublished Entry by ID. Contentful rejects a published Entry. To archive a published Entry, first invoke the Entry unpublish action.",
		Attributes:  entryActionAttributes(),
	}
}

func (*entryUnarchiveAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Returns an archived Entry to draft status. The Entry can then be edited or published. Contentful reports an error if the Entry is missing or not archived.",
		Attributes:  entryActionAttributes(),
	}
}

func (a *entryArchiveAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var target EntryIdentityModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &target)...)
	resp.Diagnostics.Append(validateEntryActionTarget(target)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, err := a.providerData.client.ArchiveEntry(ctx, cm.ArchiveEntryParams{
		SpaceID:       target.SpaceID.ValueString(),
		EnvironmentID: target.EnvironmentID.ValueString(),
		EntryID:       target.EntryID.ValueString(),
	})

	entry, ok := result.(*cm.Entry)
	if !ok {
		resp.Diagnostics.AddError("Failed to archive entry", util.ErrorDetailFromContentfulManagementResponse(result, err))

		return
	}

	resp.Diagnostics.Append(validateEntryActionIdentity(target, *entry)...)

	if !entry.Sys.ArchivedVersion.IsSet() || entry.Sys.PublishedVersion.IsSet() {
		resp.Diagnostics.AddError("Unexpected entry archive response", "Contentful returned an Entry that was not archived and unpublished.")
	}
}

func (a *entryUnarchiveAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var target EntryIdentityModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &target)...)
	resp.Diagnostics.Append(validateEntryActionTarget(target)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, err := a.providerData.client.UnarchiveEntry(ctx, cm.UnarchiveEntryParams{
		SpaceID:       target.SpaceID.ValueString(),
		EnvironmentID: target.EnvironmentID.ValueString(),
		EntryID:       target.EntryID.ValueString(),
	})

	entry, ok := result.(*cm.Entry)
	if !ok {
		resp.Diagnostics.AddError("Failed to unarchive entry", util.ErrorDetailFromContentfulManagementResponse(result, err))

		return
	}

	resp.Diagnostics.Append(validateEntryActionIdentity(target, *entry)...)

	if entry.Sys.ArchivedVersion.IsSet() || entry.Sys.PublishedVersion.IsSet() {
		resp.Diagnostics.AddError("Unexpected entry unarchive response", "Contentful returned an Entry that was not a draft.")
	}
}
