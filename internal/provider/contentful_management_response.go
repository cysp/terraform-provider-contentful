package provider

import (
	"context"
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func contentfulResponseIsNotFound(response any) bool {
	status, ok := response.(cm.StatusCodeResponse)

	return ok && status.GetStatusCode() == http.StatusNotFound
}

func contentfulResponseIsUnpublished(response any) bool {
	failure, ok := response.(cm.ErrorStatusCodeResponse)
	if !ok || failure.GetStatusCode() != http.StatusBadRequest {
		return false
	}

	remote, ok := failure.GetError()

	return ok && remote.Sys.ID == "BadRequest" && remote.Message.Value == "Not published"
}

func deleteResponseDiagnostics(response any, err error, alreadyDeletedSummary, failureSummary string) diag.Diagnostics {
	if _, ok := response.(*cm.NoContent); ok {
		return nil
	}

	detail := util.ErrorDetailFromContentfulManagementResponse(response, err)
	if contentfulResponseIsNotFound(response) {
		return diag.Diagnostics{diag.NewWarningDiagnostic(alreadyDeletedSummary, detail)}
	}

	return diag.Diagnostics{diag.NewErrorDiagnostic(failureSummary, detail)}
}

func handleResourceReadFailure(ctx context.Context, resp *resource.ReadResponse, response any, err error, summary string) {
	detail := util.ErrorDetailFromContentfulManagementResponse(response, err)
	if contentfulResponseIsNotFound(response) {
		resp.Diagnostics.AddWarning(summary, detail)
		removeResourceFromStateWithIdentity(ctx, &resp.State, resp.Identity, &resp.Diagnostics)

		return
	}

	resp.Diagnostics.AddError(summary, detail)
}
