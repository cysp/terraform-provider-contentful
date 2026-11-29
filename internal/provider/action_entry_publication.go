package provider

import (
	"context"
	"math"
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type (
	entryPublishAction   struct{ configuredAction }
	entryUnpublishAction struct{ configuredAction }
)

//nolint:ireturn
func NewEntryPublishAction() action.Action { return &entryPublishAction{} }

//nolint:ireturn
func NewEntryUnpublishAction() action.Action { return &entryUnpublishAction{} }

func (*entryPublishAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_entry_publish"
}

func (*entryUnpublishAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_entry_unpublish"
}

func entryActionAttributes() map[string]schema.Attribute {
	identifier := func(description string) schema.StringAttribute {
		return schema.StringAttribute{
			Description: description,
			Required:    true,
			Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
		}
	}

	return map[string]schema.Attribute{
		"space_id":       identifier("ID of the space containing the Entry."),
		"environment_id": identifier("ID of the environment containing the Entry. Use a concrete environment ID to keep the action bound to the same environment."),
		"entry_id":       identifier("ID of the Entry."),
	}
}

func (*entryPublishAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	attributes := entryActionAttributes()
	attributes["version"] = schema.Int64Attribute{
		Description: "Contentful sys.version of the Entry draft to publish.",
		Required:    true,
		Validators:  []validator.Int64{int64validator.Between(1, math.MaxInt)},
	}
	resp.Schema = schema.Schema{
		Description: "Publishes the whole Entry at the supplied version. A newer draft requires a new invocation with its version.",
		Attributes:  attributes,
	}
}

func (*entryUnpublishAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Unpublishes the whole Entry by ID. The action succeeds if the Entry is already unpublished. A missing Entry is an error. If someone publishes a newer version before the action runs, the action unpublishes that version.",
		Attributes:  entryActionAttributes(),
	}
}

func validateEntryActionTarget(target EntryIdentityModel) diag.Diagnostics {
	_, diags := requestRequiredString(target.SpaceID, path.Root("space_id"))
	_, environmentDiags := requestRequiredString(target.EnvironmentID, path.Root("environment_id"))
	_, entryDiags := requestRequiredString(target.EntryID, path.Root("entry_id"))

	diags.Append(environmentDiags...)
	diags.Append(entryDiags...)

	return diags
}

func (a *entryPublishAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config struct {
		EntryIdentityModel

		Version types.Int64 `tfsdk:"version"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(validateEntryActionTarget(config.EntryIdentityModel)...)

	if config.Version.ValueInt64() < 1 || config.Version.ValueInt64() > math.MaxInt {
		resp.Diagnostics.AddAttributeError(path.Root("version"), "Invalid Entry version", "Supply the positive Contentful sys.version of the Entry draft to publish.")
	}

	if resp.Diagnostics.HasError() {
		return
	}

	version := int(config.Version.ValueInt64())
	result, err := a.providerData.client.PublishEntry(ctx, cm.PublishEntryParams{
		SpaceID:            config.SpaceID.ValueString(),
		EnvironmentID:      config.EnvironmentID.ValueString(),
		EntryID:            config.EntryID.ValueString(),
		XContentfulVersion: version,
	})

	response, ok := result.(*cm.EntryStatusCode)
	if !ok {
		resp.Diagnostics.AddError("Failed to publish entry", util.ErrorDetailFromContentfulManagementResponse(result, err))

		return
	}

	resp.Diagnostics.Append(validateEntryActionIdentity(config.EntryIdentityModel, response.Response)...)
	resp.Diagnostics.Append(validateEntryPublicationResponse(version, response.Response.Sys.Version, response.Response.Sys.PublishedVersion)...)
}

func (a *entryUnpublishAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config EntryIdentityModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(validateEntryActionTarget(config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, err := a.providerData.client.UnpublishEntry(ctx, cm.UnpublishEntryParams{
		SpaceID:       config.SpaceID.ValueString(),
		EnvironmentID: config.EnvironmentID.ValueString(),
		EntryID:       config.EntryID.ValueString(),
	})
	switch response := result.(type) {
	case *cm.Entry:
		resp.Diagnostics.Append(validateEntryActionIdentity(config, *response)...)

		if response.Sys.PublishedVersion.IsSet() {
			resp.Diagnostics.AddError("Unexpected entry unpublish response", "Contentful returned an Entry with sys.publishedVersion after unpublishing.")
		}
	case *cm.NoContent:
	default:
		if !entryResponseIsNotPublished(result) {
			resp.Diagnostics.AddError("Failed to unpublish entry", util.ErrorDetailFromContentfulManagementResponse(result, err))
		}
	}
}

func validateEntryActionIdentity(expected EntryIdentityModel, entry cm.Entry) diag.Diagnostics {
	if expected != NewEntryIdentityModel(entry.Sys.Space.Sys.ID, entry.Sys.Environment.Sys.ID, entry.Sys.ID) {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Unexpected entry identity", "Contentful returned an Entry with a different space, environment, or Entry ID than the action target.")}
	}

	return nil
}

func entryResponseIsNotPublished(response any) bool {
	failure, ok := response.(cm.ErrorStatusCodeResponse)
	if !ok || failure.GetStatusCode() != http.StatusBadRequest {
		return false
	}

	detail, _ := failure.GetError()

	return detail.Sys.ID == "BadRequest" && detail.Message.Value == "Not published"
}
