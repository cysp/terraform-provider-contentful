package provider

import (
	"context"
	"errors"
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

	return deleteFailureDiagnostics(response, alreadyDeletedSummary, failureSummary, util.ErrorDetailFromContentfulManagementResponse(response, err))
}

func deleteFailureDiagnostics(response any, alreadyDeletedSummary, failureSummary, detail string) diag.Diagnostics {
	if contentfulResponseIsNotFound(response) {
		return diag.Diagnostics{diag.NewWarningDiagnostic(alreadyDeletedSummary, detail)}
	}

	return diag.Diagnostics{diag.NewErrorDiagnostic(failureSummary, detail)}
}

func handleResourceReadFailure(ctx context.Context, resp *resource.ReadResponse, response any, err error, summary string) {
	handleResourceReadFailureWithDetail(ctx, resp, response, summary, util.ErrorDetailFromContentfulManagementResponse(response, err))
}

func handleResourceReadFailureWithDetail(ctx context.Context, resp *resource.ReadResponse, response any, summary, detail string) {
	if contentfulResponseIsNotFound(response) {
		resp.Diagnostics.AddWarning(summary, detail)
		removeResourceFromStateWithIdentity(ctx, &resp.State, resp.Identity, &resp.Diagnostics)

		return
	}

	resp.Diagnostics.AddError(summary, detail)
}

// Remote errors may echo secrets even in sys.id. Only numeric status
// and allowlisted classifications are exposed, never raw response/error text.
func redactedContentfulErrorDetail(response any, err error, detail string) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "The Contentful request exceeded its deadline."
	case errors.Is(err, context.Canceled):
		return "The Contentful request was canceled."
	}

	if errorResponse, ok := response.(cm.ErrorResponse); ok {
		if remote, hasError := errorResponse.GetError(); hasError {
			switch remote.Sys.ID {
			case "NotFound", "AccessDenied", "ValidationFailed", "UnprocessableEntity", "RateLimitExceeded", "VersionMismatch":
				detail += " " + remote.Sys.ID + "."
			}
		}
	}

	return detail
}
