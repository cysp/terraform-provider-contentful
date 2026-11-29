package provider

import (
	"context"
	"math"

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
	contentTypeActivateAction   struct{ configuredAction }
	contentTypeDeactivateAction struct{ configuredAction }
)

//nolint:ireturn
func NewContentTypeActivateAction() action.Action { return &contentTypeActivateAction{} }

//nolint:ireturn
func NewContentTypeDeactivateAction() action.Action { return &contentTypeDeactivateAction{} }

func (a *contentTypeActivateAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_content_type_activate"
}

func (a *contentTypeDeactivateAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_content_type_deactivate"
}

func contentTypeActionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"space_id":        schema.StringAttribute{Required: true, Description: "ID of the Space.", Validators: []validator.String{stringvalidator.LengthAtLeast(1)}},
		"environment_id":  schema.StringAttribute{Required: true, Description: "ID of the environment containing the Content Type. Use a concrete environment ID to keep the target fixed.", Validators: []validator.String{stringvalidator.LengthAtLeast(1)}},
		"content_type_id": schema.StringAttribute{Required: true, Description: "ID of the Content Type.", Validators: []validator.String{stringvalidator.LengthAtLeast(1)}},
	}
}

func (a *contentTypeActivateAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	attributes := contentTypeActionAttributes()
	attributes["version"] = schema.Int64Attribute{Required: true, Description: "Contentful sys.version of the draft to activate.", Validators: []validator.Int64{int64validator.Between(1, math.MaxInt)}}
	resp.Schema = schema.Schema{Description: "Activates the specified version of an existing Content Type. After a version conflict, read the current draft and supply its version to retry.", Attributes: attributes}
}

func (a *contentTypeDeactivateAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Deactivates the Content Type by ID and retains its definition. The action succeeds if the Content Type is already deactivated. A missing Content Type is an error. If someone activates a newer version before the action runs, the action deactivates that version. Contentful can reject deactivation while Entries use the type. Reactivation creates a default Editor Interface and can discard prior widget settings.", Attributes: contentTypeActionAttributes()}
}

func (m ContentTypeIdentityModel) validateActionTarget() diag.Diagnostics {
	_, diags := requestRequiredString(m.SpaceID, path.Root("space_id"))
	_, environmentDiags := requestRequiredString(m.EnvironmentID, path.Root("environment_id"))
	_, contentTypeDiags := requestRequiredString(m.ContentTypeID, path.Root("content_type_id"))

	diags.Append(environmentDiags...)
	diags.Append(contentTypeDiags...)

	return diags
}

func (m ContentTypeIdentityModel) matchesContentType(sys cm.ContentTypeSys) bool {
	return m.SpaceID.ValueString() == sys.Space.Sys.ID && m.EnvironmentID.ValueString() == sys.Environment.Sys.ID && m.ContentTypeID.ValueString() == sys.ID
}

func (a *contentTypeActivateAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config struct {
		ContentTypeIdentityModel

		Version types.Int64 `tfsdk:"version"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(config.validateActionTarget()...)

	if config.Version.ValueInt64() < 1 || config.Version.ValueInt64() > math.MaxInt {
		resp.Diagnostics.AddAttributeError(path.Root("version"), "Invalid Content Type version", "Supply the positive Contentful sys.version of the draft to activate.")
	}

	if resp.Diagnostics.HasError() {
		return
	}

	spaceID, environmentID, contentTypeID := config.SpaceID.ValueString(), config.EnvironmentID.ValueString(), config.ContentTypeID.ValueString()
	// First activation creates an Editor Interface. Later activations advance its version.
	prior, err := a.providerData.client.GetContentType(ctx, cm.GetContentTypeParams{SpaceID: spaceID, EnvironmentID: environmentID, ContentTypeID: contentTypeID})

	priorType, ok := prior.(*cm.ContentType)
	if !ok {
		resp.Diagnostics.AddError("Failed to read content type before activation", util.ErrorDetailFromContentfulManagementResponse(prior, err))

		return
	}

	if !config.matchesContentType(priorType.Sys) {
		resp.Diagnostics.AddError("Unexpected Content Type identity", "The read response did not identify the requested Content Type.")

		return
	}

	version := int(config.Version.ValueInt64())
	result, err := a.providerData.client.ActivateContentType(ctx, cm.ActivateContentTypeParams{SpaceID: spaceID, EnvironmentID: environmentID, ContentTypeID: contentTypeID, XContentfulVersion: version})

	activated, ok := result.(*cm.ContentTypeStatusCode)
	if !ok {
		resp.Diagnostics.AddError("Failed to activate content type", util.ErrorDetailFromContentfulManagementResponse(result, err))

		return
	}

	if !config.matchesContentType(activated.Response.Sys) {
		resp.Diagnostics.AddError("Unexpected Content Type identity", "The activation response did not identify the requested Content Type.")

		return
	}

	for _, diagnostic := range validateContentTypeActivationResponse(version, activated.Response) {
		resp.Diagnostics.AddError(diagnostic.Summary(), diagnostic.Detail())
	}

	if !resp.Diagnostics.HasError() && priorType.Sys.PublishedVersion.IsSet() {
		a.providerData.editorInterfaceVersionOffset.Increment(spaceID, environmentID, contentTypeID)
	}
}

func (a *contentTypeDeactivateAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config ContentTypeIdentityModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(config.validateActionTarget()...)

	if resp.Diagnostics.HasError() {
		return
	}

	spaceID, environmentID, contentTypeID := config.SpaceID.ValueString(), config.EnvironmentID.ValueString(), config.ContentTypeID.ValueString()

	result, err := a.providerData.client.DeactivateContentType(ctx, cm.DeactivateContentTypeParams{SpaceID: spaceID, EnvironmentID: environmentID, ContentTypeID: contentTypeID})
	switch value := result.(type) {
	case *cm.ContentType:
		if !config.matchesContentType(value.Sys) || value.Sys.PublishedVersion.IsSet() {
			resp.Diagnostics.AddError("Unexpected Content Type deactivation response", "The response must identify the requested Content Type with no publishedVersion.")

			return
		}
	case *cm.NoContent:
	default:
		if !contentfulResponseIsNotPublished(result) {
			resp.Diagnostics.AddError("Failed to deactivate content type", util.ErrorDetailFromContentfulManagementResponse(result, err))

			return
		}
	}

	a.providerData.editorInterfaceVersionOffset.Reset(spaceID, environmentID, contentTypeID)
}
