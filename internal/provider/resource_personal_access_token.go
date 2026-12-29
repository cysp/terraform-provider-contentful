package provider

import (
	"context"
	"fmt"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = (*personalAccessTokenResource)(nil)
	_ resource.ResourceWithConfigure   = (*personalAccessTokenResource)(nil)
	_ resource.ResourceWithIdentity    = (*personalAccessTokenResource)(nil)
	_ resource.ResourceWithImportState = (*personalAccessTokenResource)(nil)
)

//nolint:ireturn
func NewPersonalAccessTokenResource() resource.Resource {
	return &personalAccessTokenResource{}
}

type personalAccessTokenResource struct {
	providerData ContentfulProviderData
}

func personalAccessTokenIdentityAttributeNames() []string { return []string{"id"} }

func (r *personalAccessTokenResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_personal_access_token"
}

func (r *personalAccessTokenResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = PersonalAccessTokenResourceSchema(ctx)
}

func (r *personalAccessTokenResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(setProviderData(req.ProviderData, &r.providerData)...)
}

func (r *personalAccessTokenResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(personalAccessTokenIdentityAttributeNames())
}

func (r *personalAccessTokenResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ImportStatePassthroughMultipartID(ctx, personalAccessTokenIdentityAttributeNames(), req, resp)
}

func (r *personalAccessTokenResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan PersonalAccessTokenModel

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

	request, requestDiags := plan.ToPersonalAccessTokenRequestData(ctx)
	resp.Diagnostics.Append(requestDiags...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, err := r.providerData.client.CreatePersonalAccessToken(ctx, &request)

	tflog.Info(ctx, "personal_access_token.create", map[string]any{
		// "request": request, omitted to avoid logging sensitive values
		// "response": response, omitted to avoid logging sensitive values
		"err": err,
	})

	var data PersonalAccessTokenModel

	switch response := response.(type) {
	case *cm.PersonalAccessTokenStatusCode:
		if response.Response.Sys.ID == "" {
			addMissingGeneratedIDError(&resp.Diagnostics, "id")

			return
		}

		// Create has no prior token to preserve when the response omits it.
		data = NewPersonalAccessTokenResourceModelFromResponse(response.Response, types.StringNull(), plan.ExpiresIn)

	default:
		resp.Diagnostics.AddError("Failed to create personal access token", util.ErrorDetailFromContentfulManagementResponse(response, err))
	}

	if resp.Diagnostics.HasError() {
		return
	}

	data.Timeouts = plan.Timeouts

	resp.Diagnostics.Append(setResourceIdentityAndState(ctx, resp.Identity, &resp.State, personalAccessTokenIdentityAttributeNames(), &data)...)
}

func (r *personalAccessTokenResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state PersonalAccessTokenModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	checkResourceID(&resp.Diagnostics, "id", state.ID)

	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceReadContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.GetPersonalAccessTokenParams{
		AccessTokenID: state.ID.ValueString(),
	}

	response, err := r.providerData.client.GetPersonalAccessToken(ctx, params)

	tflog.Info(ctx, "personal_access_token.read", map[string]any{"params": params})

	result, ok := response.(*cm.PersonalAccessToken)
	if !ok {
		summary := fmt.Sprintf("Failed to read personal access token (ID %q)", params.AccessTokenID)
		detail := personalAccessTokenErrorDetail(response, err)
		handleResourceReadFailureWithDetail(ctx, resp, response, summary, detail)

		return
	}

	data := NewPersonalAccessTokenResourceModelFromResponse(*result, state.Token, state.ExpiresIn)

	data.Timeouts = state.Timeouts

	resp.Diagnostics.Append(setResourceReadState(ctx, req.State, resp.Identity, &resp.State, personalAccessTokenIdentityAttributeNames(), &data)...)
}

func (r *personalAccessTokenResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state, plan PersonalAccessTokenModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	state.Timeouts = plan.Timeouts

	resp.Diagnostics.Append(setResourceIdentityAndState(ctx, resp.Identity, &resp.State, personalAccessTokenIdentityAttributeNames(), &state)...)
}

func (r *personalAccessTokenResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state PersonalAccessTokenModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	checkResourceID(&resp.Diagnostics, "id", state.ID)

	if resp.Diagnostics.HasError() {
		return
	}

	// Revocation is irreversible. Refresh can confirm it after a failed Delete.
	if !state.RevokedAt.IsNull() && !state.RevokedAt.IsUnknown() {
		return
	}

	ctx, cancel, timeoutDiagnostics := resourceDeleteContext(ctx, state.Timeouts)
	resp.Diagnostics.Append(timeoutDiagnostics...)

	if resp.Diagnostics.HasError() {
		return
	}

	defer cancel()

	params := cm.RevokePersonalAccessTokenParams{
		AccessTokenID: state.ID.ValueString(),
	}

	response, err := r.providerData.client.RevokePersonalAccessToken(ctx, params)

	tflog.Info(ctx, "personal_access_token.delete", map[string]any{"params": params})

	failureSummary := fmt.Sprintf("Failed to revoke personal access token (ID %q)", params.AccessTokenID)

	if result, ok := response.(*cm.PersonalAccessTokenStatusCode); ok {
		if result.Response.Sys.ID == "" || result.Response.Sys.ID != params.AccessTokenID {
			resp.Diagnostics.AddError(failureSummary, "The response did not identify the requested personal access token, so the provider could not confirm revocation.")
		} else if _, ok := result.Response.RevokedAt.Get(); !ok {
			resp.Diagnostics.AddError(failureSummary, "Contentful returned a token without a revocation timestamp, so the provider could not confirm revocation.")
		}

		return
	}

	notFoundSummary := fmt.Sprintf("Personal access token not found (ID %q)", params.AccessTokenID)
	detail := personalAccessTokenErrorDetail(response, err)
	resp.Diagnostics.Append(deleteFailureDiagnostics(response, notFoundSummary, failureSummary, detail)...)
}

func personalAccessTokenErrorDetail(response any, err error) string {
	detail := "Contentful did not return a usable personal access token response."
	if status, ok := response.(cm.StatusCodeResponse); ok {
		detail = fmt.Sprintf("Contentful returned HTTP %d.", status.GetStatusCode())
	}

	return redactedContentfulErrorDetail(response, err, detail)
}
