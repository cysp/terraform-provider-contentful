package provider

import (
	"context"
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                 = (*appInstallationResource)(nil)
	_ resource.ResourceWithConfigure    = (*appInstallationResource)(nil)
	_ resource.ResourceWithIdentity     = (*appInstallationResource)(nil)
	_ resource.ResourceWithUpgradeState = (*appInstallationResource)(nil)
	_ resource.ResourceWithImportState  = (*appInstallationResource)(nil)
)

//nolint:ireturn
func NewAppInstallationResource() resource.Resource {
	return &appInstallationResource{}
}

type appInstallationResource struct {
	providerData ContentfulProviderData
}

func appInstallationIdentityAttributeNames() []string {
	return []string{"space_id", "environment_id", "app_definition_id"}
}

func (r *appInstallationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_app_installation"
}

func (r *appInstallationResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = AppInstallationResourceSchema(ctx)
}

func (r *appInstallationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &r.providerData)...)
}

func (r *appInstallationResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(appInstallationIdentityAttributeNames())
}

func (r *appInstallationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ImportStatePassthroughMultipartID(ctx, appInstallationIdentityAttributeNames(), req, resp)
}

func (r *appInstallationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AppInstallationModel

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

	resp.Diagnostics.Append(r.apply(ctx, plan, nil, resp.Identity, &resp.State)...)
}

func (r *appInstallationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AppInstallationModel

	resp.Diagnostics.Append(state.readState(ctx, req.State)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceReadContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.GetAppInstallationParams{
		SpaceID:         state.SpaceID.ValueString(),
		EnvironmentID:   state.EnvironmentID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
	}

	var status int

	response, err := r.providerData.client.GetAppInstallation(ctx, params, captureAppInstallationStatus(&status))

	tflog.Info(ctx, "app_installation.read", map[string]any{"params": params})

	result, ok := response.(*cm.AppInstallation)
	if !ok {
		detail := appInstallationErrorDetail(http.MethodGet, status, response, err)
		handleResourceReadFailureWithDetail(ctx, resp, response, "Failed to read app installation", detail)

		return
	}

	data, responseModelDiags := NewAppInstallationResourceModelFromResponse(*result, state)
	resp.Diagnostics.Append(responseModelDiags...)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(setResourceReadState(ctx, req.State, resp.Identity, &resp.State, appInstallationIdentityAttributeNames(), &data)...)
}

func (r *appInstallationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state AppInstallationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(state.readState(ctx, req.State)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceUpdateContext(ctx, plan.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	resp.Diagnostics.Append(r.apply(ctx, plan, &state, resp.Identity, &resp.State)...)
}

func setAppInstallationMutationState(ctx context.Context, identity *tfsdk.ResourceIdentity, state *tfsdk.State, params cm.PutAppInstallationParams, plan AppInstallationModel, response cm.AppInstallation) diag.Diagnostics {
	model, diags := NewAppInstallationResourceModelFromResponse(response, plan)
	if diags.HasError() {
		for i, d := range diags {
			if d.Severity() == diag.SeverityError {
				diags[i] = diag.NewErrorDiagnostic(d.Summary(), d.Detail()+" Contentful accepted the write. Review the installation before applying again.")
			}
		}

		return diags
	}

	endpoint := map[string]string{"space_id": params.SpaceID, "environment_id": params.EnvironmentID, "app_definition_id": params.AppDefinitionID}
	stateDiags, identityDiags := setResourceMutationState(ctx, identity, state, appInstallationIdentityAttributeNames(), &model, "app installation", endpoint)
	diags.Append(stateDiags...)
	diags.Append(identityDiags...)

	if diags.HasError() {
		return diags
	}

	// An attribute diagnostic can include the HCL expression containing a secret.
	equal, comparisonDiags := installationParametersEquivalent(ctx, plan.Parameters, model.Parameters)
	if comparisonDiags.HasError() {
		diags.AddError("Could not compare App Installation parameters", "Contentful accepted the write. Review the installation before applying again.")
	} else if !equal {
		diags.AddError("Contentful returned different App Installation parameters", "Contentful accepted the write but returned parameters that differ from the plan. Review the installation before applying again.")
	}

	return diags
}

func (r *appInstallationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AppInstallationModel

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

	params := cm.DeleteAppInstallationParams{
		SpaceID:         state.SpaceID.ValueString(),
		EnvironmentID:   state.EnvironmentID.ValueString(),
		AppDefinitionID: state.AppDefinitionID.ValueString(),
	}

	var status int

	response, err := r.providerData.client.DeleteAppInstallation(ctx, params, captureAppInstallationStatus(&status))

	tflog.Info(ctx, "app_installation.delete", map[string]any{"params": params})

	if _, ok := response.(*cm.NoContent); ok {
		return
	}

	detail := appInstallationErrorDetail(http.MethodDelete, status, response, err)
	resp.Diagnostics.Append(deleteFailureDiagnostics(response, "App installation not found", "Failed to uninstall app", detail)...)
}

func (r *appInstallationResource) apply(ctx context.Context, plan AppInstallationModel, prior *AppInstallationModel, identity *tfsdk.ResourceIdentity, state *tfsdk.State) diag.Diagnostics {
	marketplace, diags := plan.ToXContentfulMarketplaceHeaderValue()
	request, requestDiags := plan.ToAppInstallationData()
	diags.Append(requestDiags...)

	if diags.HasError() {
		return diags
	}

	operation := "create"

	if prior != nil {
		operation = "update"

		parametersEqual, parameterDiags := installationParametersEquivalent(ctx, plan.Parameters, prior.Parameters)
		if parameterDiags.HasError() {
			diags.AddAttributeError(path.Root("parameters"), "Failed to compare app installation parameters", "The planned and prior app installation parameters could not be compared as JSON.")

			return diags
		}

		if parametersEqual && plan.Marketplace.Equal(prior.Marketplace) {
			prior.Timeouts = plan.Timeouts
			diags.Append(setResourceIdentityAndState(ctx, identity, state, appInstallationIdentityAttributeNames(), prior)...)

			return diags
		}
	}

	params := cm.PutAppInstallationParams{
		SpaceID:                plan.SpaceID.ValueString(),
		EnvironmentID:          plan.EnvironmentID.ValueString(),
		AppDefinitionID:        plan.AppDefinitionID.ValueString(),
		XContentfulMarketplace: marketplace,
	}

	var status int

	response, err := r.providerData.client.PutAppInstallation(ctx, &request, params, captureAppInstallationStatus(&status))

	tflog.Info(ctx, "app_installation."+operation, map[string]any{"params": params})

	result, ok := response.(*cm.AppInstallationStatusCode)
	if !ok {
		diags.AddError("Failed to "+operation+" app installation", appInstallationErrorDetail(http.MethodPut, status, response, err))

		return diags
	}

	diags.Append(setAppInstallationMutationState(ctx, identity, state, params, plan, result.Response)...)

	return diags
}
