package provider

import (
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func contentfulResponseIsNotFound(response any) bool {
	status, ok := response.(cm.StatusCodeResponse)

	return ok && status.GetStatusCode() == http.StatusNotFound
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
