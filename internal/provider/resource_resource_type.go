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
	_ resource.Resource                = (*appDefinitionResourceTypeResource)(nil)
	_ resource.ResourceWithConfigure   = (*appDefinitionResourceTypeResource)(nil)
	_ resource.ResourceWithIdentity    = (*appDefinitionResourceTypeResource)(nil)
	_ resource.ResourceWithImportState = (*appDefinitionResourceTypeResource)(nil)
)

//nolint:ireturn
func NewResourceTypeResource() resource.Resource {
	return &appDefinitionResourceTypeResource{}
}

type appDefinitionResourceTypeResource struct {
	providerData ContentfulProviderData
}

func resourceTypeIdentityAttributeNames() []string {
	return []string{"organization_id", "app_definition_id", "resource_type_id"}
}

func (r *appDefinitionResourceTypeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_resource_type"
}

func (r *appDefinitionResourceTypeResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceTypeResourceSchema(ctx)
}

func (r *appDefinitionResourceTypeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &r.providerData)...)
}

func (r *appDefinitionResourceTypeResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(resourceTypeIdentityAttributeNames())
}

func (r *appDefinitionResourceTypeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ImportStatePassthroughMultipartID(ctx, resourceTypeIdentityAttributeNames(), req, resp)
}

func (r *appDefinitionResourceTypeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ResourceTypeModel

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

func (r *appDefinitionResourceTypeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ResourceTypeModel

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

	params := cm.GetResourceTypeParams{
		OrganizationID:  state.OrganizationID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
		ResourceTypeID:  state.ResourceTypeID.ValueString(),
	}

	response, err := r.providerData.client.GetResourceType(ctx, params)

	tflog.Info(ctx, "resource_type.read", map[string]any{
		"params":   params,
		"response": response,
		"err":      err,
	})

	var data ResourceTypeModel

	switch response := response.(type) {
	case *cm.ResourceType:
		data = NewResourceTypeResourceModelFromResponse(*response)

	default:
		if contentfulResponseIsNotFound(response) {
			resp.Diagnostics.AddWarning("Failed to read resource type definition", util.ErrorDetailFromContentfulManagementResponse(response, err))
			removeResourceFromStateWithIdentity(ctx, &resp.State, resp.Identity, &resp.Diagnostics)

			return
		}

		resp.Diagnostics.AddError("Failed to read resource type definition", util.ErrorDetailFromContentfulManagementResponse(response, err))
	}

	if resp.Diagnostics.HasError() {
		return
	}

	data.Timeouts = state.Timeouts

	resp.Diagnostics.Append(setResourceReadState(ctx, req.State, resp.Identity, &resp.State, resourceTypeIdentityAttributeNames(), &data)...)
}

func (r *appDefinitionResourceTypeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if saveTimeoutOnlyUpdate(ctx, req, resp, resourceTypeIdentityAttributeNames()) {
		return
	}

	var plan ResourceTypeModel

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
func (r *appDefinitionResourceTypeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ResourceTypeModel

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

	params := cm.DeleteResourceTypeParams{
		OrganizationID:  state.OrganizationID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
		ResourceTypeID:  state.ResourceTypeID.ValueString(),
	}

	response, err := r.providerData.client.DeleteResourceType(ctx, params)

	tflog.Info(ctx, "resource_type.delete", map[string]any{
		"params":   params,
		"response": response,
		"err":      err,
	})

	switch response := response.(type) {
	case *cm.NoContent:

	default:
		if contentfulResponseIsNotFound(response) {
			resp.Diagnostics.AddWarning("Resource type definition already deleted", util.ErrorDetailFromContentfulManagementResponse(response, err))

			return
		}

		resp.Diagnostics.AddError("Failed to delete resource type definition", util.ErrorDetailFromContentfulManagementResponse(response, err))
	}
}

func (r *appDefinitionResourceTypeResource) put(ctx context.Context, plan ResourceTypeModel, operation string, identity *tfsdk.ResourceIdentity, state *tfsdk.State) diag.Diagnostics {
	params := cm.PutResourceTypeParams{
		OrganizationID:  plan.OrganizationID.ValueString(),
		AppDefinitionID: plan.AppDefinitionID.ValueString(),
		ResourceTypeID:  plan.ResourceTypeID.ValueString(),
	}

	request, diags := plan.ToResourceTypeData(ctx, path.Empty())
	if diags.HasError() {
		return diags
	}

	response, err := r.providerData.client.PutResourceType(ctx, &request, params)

	tflog.Info(ctx, "resource_type."+operation, map[string]any{
		"params":   params,
		"request":  request,
		"response": response,
		"err":      err,
	})

	result, ok := response.(*cm.ResourceTypeStatusCode)
	if !ok {
		diags.AddError("Failed to "+operation+" resource type definition", util.ErrorDetailFromContentfulManagementResponse(response, err))

		return diags
	}

	data := NewResourceTypeResourceModelFromResponse(result.Response)
	data.Timeouts = plan.Timeouts

	stateDiags, identityDiags := setResourceMutationState(ctx, identity, state, resourceTypeIdentityAttributeNames(), &data, "resource type", map[string]string{"organization_id": params.OrganizationID, "app_definition_id": params.AppDefinitionID, "resource_type_id": params.ResourceTypeID})
	diags.Append(stateDiags...)
	diags.Append(identityDiags...)

	return diags
}
