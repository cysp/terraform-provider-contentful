//nolint:dupl
package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = (*appDefinitionResource)(nil)
	_ resource.ResourceWithConfigure   = (*appDefinitionResource)(nil)
	_ resource.ResourceWithIdentity    = (*appDefinitionResource)(nil)
	_ resource.ResourceWithImportState = (*appDefinitionResource)(nil)
)

//nolint:ireturn
func NewAppDefinitionResource() resource.Resource {
	return &appDefinitionResource{}
}

type appDefinitionResource struct {
	providerData ContentfulProviderData
}

func appDefinitionIdentityAttributeNames() []string {
	return []string{"organization_id", "app_definition_id"}
}

func (r *appDefinitionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_app_definition"
}

func (r *appDefinitionResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = AppDefinitionResourceSchema(ctx)
}

func (r *appDefinitionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &r.providerData)...)
}

func (r *appDefinitionResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(appDefinitionIdentityAttributeNames())
}

func (r *appDefinitionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ImportStatePassthroughMultipartID(ctx, appDefinitionIdentityAttributeNames(), req, resp)
}

func prepareAppDefinitionRequest(ctx context.Context, rawPlan tfsdk.Plan, rawConfig tfsdk.Config) (AppDefinitionResourceModel, cm.AppDefinitionData, diag.Diagnostics) {
	diags := validateAppDefinitionPlannedLocations(ctx, rawPlan)
	diags.Append(validateAppDefinitionPlannedParameters(ctx, rawPlan)...)

	if diags.HasError() {
		return AppDefinitionResourceModel{}, cm.AppDefinitionData{}, diags
	}

	var plan, config AppDefinitionResourceModel
	diags.Append(rawPlan.Get(ctx, &plan)...)
	diags.Append(rawConfig.Get(ctx, &config)...)

	if diags.HasError() {
		return AppDefinitionResourceModel{}, cm.AppDefinitionData{}, diags
	}

	request, requestDiags := plan.ToAppDefinitionData(config.AppDefinitionBaseModel, path.Empty())
	diags.Append(requestDiags...)

	return plan, request, diags
}

func (r *appDefinitionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	plan, request, requestDiags := prepareAppDefinitionRequest(ctx, req.Plan, req.Config)
	resp.Diagnostics.Append(requestDiags...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceCreateContext(ctx, plan.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.CreateAppDefinitionParams{
		OrganizationID: plan.OrganizationID.ValueString(),
	}

	response, err := r.providerData.client.CreateAppDefinition(ctx, &request, params)

	tflog.Info(ctx, "app_definition.create", map[string]any{
		"params":   params,
		"request":  request,
		"response": response,
		"err":      err,
	})

	result, ok := response.(*cm.AppDefinitionStatusCode)
	if !ok {
		resp.Diagnostics.AddError("Failed to create app definition", util.ErrorDetailFromContentfulManagementResponse(response, err))

		return
	}

	data := NewAppDefinitionResourceModelFromResponse(result.Response)
	data.Timeouts = plan.Timeouts

	stateDiags, identityDiags := setResourceMutationState(ctx, resp.Identity, &resp.State, appDefinitionIdentityAttributeNames(), &data, "app definition", map[string]string{"organization_id": params.OrganizationID})
	resp.Diagnostics.Append(stateDiags...)
	resp.Diagnostics.Append(identityDiags...)
}

//nolint:dupl
func (r *appDefinitionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AppDefinitionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	checkResourceID(&resp.Diagnostics, "app_definition_id", state.AppDefinitionID)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceReadContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.GetAppDefinitionParams{
		OrganizationID:  state.OrganizationID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
	}

	response, err := r.providerData.client.GetAppDefinition(ctx, params)

	tflog.Info(ctx, "app_definition.read", map[string]any{
		"params":   params,
		"response": response,
		"err":      err,
	})

	result, ok := response.(*cm.AppDefinition)
	if !ok {
		handleResourceReadFailure(ctx, resp, response, err, "Failed to read app definition")

		return
	}

	data := NewAppDefinitionResourceModelFromResponse(*result)
	data.Timeouts = state.Timeouts

	resp.Diagnostics.Append(setResourceReadState(ctx, req.State, resp.Identity, &resp.State, appDefinitionIdentityAttributeNames(), &data)...)
}

//nolint:dupl
func (r *appDefinitionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if saveTimeoutOnlyUpdate(ctx, req, resp, appDefinitionIdentityAttributeNames()) {
		return
	}

	plan, request, requestDiags := prepareAppDefinitionRequest(ctx, req.Plan, req.Config)
	resp.Diagnostics.Append(requestDiags...)
	checkResourceID(&resp.Diagnostics, "app_definition_id", plan.AppDefinitionID)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceUpdateContext(ctx, plan.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.PutAppDefinitionParams{
		OrganizationID:  plan.OrganizationID.ValueString(),
		AppDefinitionID: plan.AppDefinitionID.ValueString(),
	}

	response, err := r.providerData.client.PutAppDefinition(ctx, &request, params)

	tflog.Info(ctx, "app_definition.update", map[string]any{
		"params":   params,
		"request":  request,
		"response": response,
		"err":      err,
	})

	result, ok := response.(*cm.AppDefinitionStatusCode)
	if !ok {
		resp.Diagnostics.AddError("Failed to update app definition", util.ErrorDetailFromContentfulManagementResponse(response, err))

		return
	}

	data := NewAppDefinitionResourceModelFromResponse(result.Response)
	data.Timeouts = plan.Timeouts

	stateDiags, identityDiags := setResourceMutationState(ctx, resp.Identity, &resp.State, appDefinitionIdentityAttributeNames(), &data, "app definition", map[string]string{"organization_id": params.OrganizationID, "app_definition_id": params.AppDefinitionID})
	resp.Diagnostics.Append(stateDiags...)
	resp.Diagnostics.Append(identityDiags...)
}

//nolint:dupl
func (r *appDefinitionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AppDefinitionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	checkResourceID(&resp.Diagnostics, "app_definition_id", state.AppDefinitionID)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceDeleteContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.DeleteAppDefinitionParams{
		OrganizationID:  state.OrganizationID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
	}

	response, err := r.providerData.client.DeleteAppDefinition(ctx, params)

	tflog.Info(ctx, "app_definition.delete", map[string]any{
		"params":   params,
		"response": response,
		"err":      err,
	})

	resp.Diagnostics.Append(deleteResponseDiagnostics(response, err, "App definition already deleted", "Failed to delete app definition")...)
}
