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
	_ resource.Resource                = (*appDefinitionResourceProviderResource)(nil)
	_ resource.ResourceWithConfigure   = (*appDefinitionResourceProviderResource)(nil)
	_ resource.ResourceWithIdentity    = (*appDefinitionResourceProviderResource)(nil)
	_ resource.ResourceWithImportState = (*appDefinitionResourceProviderResource)(nil)
)

//nolint:ireturn
func NewResourceProviderResource() resource.Resource {
	return &appDefinitionResourceProviderResource{}
}

type appDefinitionResourceProviderResource struct {
	providerData ContentfulProviderData
}

func resourceProviderIdentityAttributeNames() []string {
	return []string{"organization_id", "app_definition_id"}
}

func (r *appDefinitionResourceProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_provider"
}

func (r *appDefinitionResourceProviderResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceProviderResourceSchema(ctx)
}

func (r *appDefinitionResourceProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &r.providerData)...)
}

func (r *appDefinitionResourceProviderResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(resourceProviderIdentityAttributeNames())
}

func (r *appDefinitionResourceProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ImportStatePassthroughMultipartID(ctx, resourceProviderIdentityAttributeNames(), req, resp)
}

func (r *appDefinitionResourceProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ResourceProviderModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceCreateContext(ctx, plan.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	resp.Diagnostics.Append(r.put(ctx, plan, "create", resp.Identity, &resp.State)...)
}

//nolint:dupl
func (r *appDefinitionResourceProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ResourceProviderModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceReadContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.GetResourceProviderParams{
		OrganizationID:  state.OrganizationID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
	}

	response, err := r.providerData.client.GetResourceProvider(ctx, params)

	tflog.Info(ctx, "resource_provider.read", map[string]any{
		"params":   params,
		"response": response,
		"err":      err,
	})

	var data ResourceProviderModel

	switch response := response.(type) {
	case *cm.ResourceProvider:
		data = NewResourceProviderResourceModelFromResponse(*response)

	default:
		if contentfulResponseIsNotFound(response) {
			resp.Diagnostics.AddWarning("Failed to read resource provider definition", util.ErrorDetailFromContentfulManagementResponse(response, err))
			removeResourceFromStateWithIdentity(ctx, &resp.State, resp.Identity, &resp.Diagnostics)

			return
		}

		resp.Diagnostics.AddError("Failed to read resource provider definition", util.ErrorDetailFromContentfulManagementResponse(response, err))
	}

	if resp.Diagnostics.HasError() {
		return
	}

	data.Timeouts = state.Timeouts

	resp.Diagnostics.Append(setResourceReadState(ctx, req.State, resp.Identity, &resp.State, resourceProviderIdentityAttributeNames(), &data)...)
}

func (r *appDefinitionResourceProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if saveTimeoutOnlyUpdate(ctx, req, resp, resourceProviderIdentityAttributeNames()) {
		return
	}

	var plan ResourceProviderModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceUpdateContext(ctx, plan.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	resp.Diagnostics.Append(r.put(ctx, plan, "update", resp.Identity, &resp.State)...)
}

//nolint:dupl
func (r *appDefinitionResourceProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ResourceProviderModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceDeleteContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.DeleteResourceProviderParams{
		OrganizationID:  state.OrganizationID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
	}

	response, err := r.providerData.client.DeleteResourceProvider(ctx, params)

	tflog.Info(ctx, "resource_provider.delete", map[string]any{
		"params":   params,
		"response": response,
		"err":      err,
	})

	switch response := response.(type) {
	case *cm.NoContent:

	default:
		if contentfulResponseIsNotFound(response) {
			resp.Diagnostics.AddWarning("Resource provider definition already deleted", util.ErrorDetailFromContentfulManagementResponse(response, err))

			return
		}

		resp.Diagnostics.AddError("Failed to delete resource provider definition", util.ErrorDetailFromContentfulManagementResponse(response, err))
	}
}

func (r *appDefinitionResourceProviderResource) put(ctx context.Context, plan ResourceProviderModel, operation string, identity *tfsdk.ResourceIdentity, state *tfsdk.State) diag.Diagnostics {
	params := cm.PutResourceProviderParams{
		OrganizationID:  plan.OrganizationID.ValueString(),
		AppDefinitionID: plan.AppDefinitionID.ValueString(),
	}

	request, diags := plan.ToResourceProviderRequest(ctx, path.Empty())
	if diags.HasError() {
		return diags
	}

	response, err := r.providerData.client.PutResourceProvider(ctx, &request, params)

	tflog.Info(ctx, "resource_provider."+operation, map[string]any{
		"params":   params,
		"request":  request,
		"response": response,
		"err":      err,
	})

	result, ok := response.(*cm.ResourceProviderStatusCode)
	if !ok {
		diags.AddError("Failed to "+operation+" resource provider definition", util.ErrorDetailFromContentfulManagementResponse(response, err))

		return diags
	}

	data := NewResourceProviderResourceModelFromResponse(result.Response)
	data.Timeouts = plan.Timeouts

	stateDiags, identityDiags := setResourceMutationState(ctx, identity, state, resourceProviderIdentityAttributeNames(), &data, "resource provider", map[string]string{"organization_id": params.OrganizationID, "app_definition_id": params.AppDefinitionID})
	diags.Append(stateDiags...)
	diags.Append(identityDiags...)

	return diags
}
