package provider

import (
	"net/http"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

func contentfulResponseIsNotFound(response any) bool {
	status, ok := response.(cm.StatusCodeResponse)

	return ok && status.GetStatusCode() == http.StatusNotFound
}

func contentfulResponseIsNotPublished(response any) bool {
	failure, ok := response.(cm.ErrorStatusCodeResponse)
	if !ok || failure.GetStatusCode() != http.StatusBadRequest {
		return false
	}

	detail, _ := failure.GetError()

	return detail.Sys.ID == "BadRequest" && detail.Message.Value == "Not published"
}
