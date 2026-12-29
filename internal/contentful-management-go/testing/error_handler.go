package cmtesting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"
)

func errorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errAppAccessDenied) {
		_ = WriteContentfulManagementErrorResponse(w, http.StatusForbidden, "AccessDenied", nil, nil)

		return
	}

	if _, ok := errors.AsType[*ogenerrors.SecurityError](err); ok || errors.Is(err, ErrAccessTokenInvalid) {
		message := "The access token you sent could not be found or is invalid."
		_ = WriteContentfulManagementErrorResponse(w, http.StatusUnauthorized, "AccessTokenInvalid", &message, nil)

		return
	}

	if isMissingTaxonomyDeleteVersion(r, err) {
		const detail = "Invalid input: expected number, received NaN"

		details, detailsErr := taxonomyDeleteVersionValidationDetails("invalid_type", detail)
		if detailsErr == nil {
			message := "Validation error"
			_ = WriteContentfulManagementErrorResponse(w, http.StatusUnprocessableEntity, "ValidationFailed", &message, details)

			return
		}
	}

	if writeWebhookCreateHeaderDecodeError(w, err) {
		return
	}

	if isMissingWebhookTopics(err) && writeWebhookValidationIssues(w, []webhookValidationIssue{missingWebhookTopicsIssue()}) {
		return
	}

	if writeWebhookSigningSecretDecodeError(w, err) {
		return
	}

	if writeLivePreviewVariablesDecodeError(w, err) {
		return
	}

	ogenerrors.DefaultErrorHandler(ctx, w, r, err)
}

func isMissingWebhookTopics(err error) bool {
	decodeRequestErr, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok || (decodeRequestErr.OperationName() != cm.CreateWebhookDefinitionOperation && decodeRequestErr.OperationName() != cm.PutWebhookDefinitionOperation) {
		return false
	}

	validationErr, ok := errors.AsType[*validate.Error](decodeRequestErr)
	if !ok {
		return false
	}

	for _, field := range validationErr.Fields {
		if field.Name == "topics" && errors.Is(field.Error, validate.ErrFieldRequired) {
			return true
		}
	}

	return false
}

func isMissingTaxonomyDeleteVersion(r *http.Request, err error) bool {
	if r.Method != http.MethodDelete || len(r.Header.Values("X-Contentful-Version")) != 0 {
		return false
	}

	if !strings.Contains(r.URL.Path, "/taxonomy/concepts/") && !strings.Contains(r.URL.Path, "/taxonomy/concept-schemes/") {
		return false
	}

	var decodeParamsErr *ogenerrors.DecodeParamsError

	var decodeParamErr *ogenerrors.DecodeParamError

	return errors.As(err, &decodeParamsErr) && errors.As(err, &decodeParamErr) && decodeParamErr.Name == "X-Contentful-Version"
}

func writeLivePreviewVariablesDecodeError(w http.ResponseWriter, err error) bool {
	params, ok := errors.AsType[*ogenerrors.DecodeParamsError](err)
	if ok && params.OperationName() == "PutLivePreviewVariables" {
		param, ok := errors.AsType[*ogenerrors.DecodeParamError](params)
		if ok && param.Name == "X-Contentful-Version" {
			_ = WriteContentfulManagementErrorResponse(w, http.StatusBadRequest, "BadRequest", new("The 'x-contentful-version' header is missing or invalid."), nil)

			return true
		}
	}

	request, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok || request.OperationName() != "PutLivePreviewVariables" {
		return false
	}

	if validation, ok := errors.AsType[*validate.Error](request); ok {
		for _, field := range validation.Fields {
			if field.Name == "variables" && errors.Is(field.Error, validate.ErrFieldRequired) {
				_ = WriteContentfulManagementErrorResponse(w, http.StatusUnprocessableEntity, "ValidationFailed", new("Validation error"), []byte(`{"errors":[{"name":"type","type":"Object","details":"The type of \"value\" is incorrect, expected type: Object"}]}`))

				return true
			}
		}
	}

	body, ok := errors.AsType[*ogenerrors.DecodeBodyError](request)
	if ok && !json.Valid(body.Body) {
		_ = WriteContentfulManagementResponse(w, http.StatusBadRequest, json.RawMessage(`{"statusCode":400,"error":"Bad Request","message":"Invalid request payload JSON format"}`))

		return true
	}

	return false
}

func writeWebhookSigningSecretDecodeError(w http.ResponseWriter, err error) bool {
	request, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok || request.OperationName() != "PutWebhookSigningSecret" {
		return false
	}

	body, bodyError := errors.AsType[*ogenerrors.DecodeBodyError](request)
	if bodyError && !json.Valid(body.Body) {
		_ = WriteContentfulManagementErrorResponse(w, http.StatusBadRequest, "BadRequest", new("Invalid request payload JSON format"), nil)

		return true
	}

	_, validationError := errors.AsType[*validate.Error](request)
	if bodyError || validationError || errors.Is(request, validate.ErrBodyRequired) {
		_ = WriteContentfulManagementErrorResponse(w, http.StatusUnprocessableEntity, "ValidationFailed", new("Validation error"), nil)

		return true
	}

	return false
}

// The POST decoder requires a value for each header. Recover field presence
// from a malformed POST so the fixture returns CMA's ordered header issues.
func writeWebhookCreateHeaderDecodeError(w http.ResponseWriter, err error) bool {
	request, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok || request.OperationName() != cm.CreateWebhookDefinitionOperation {
		return false
	}

	body, ok := errors.AsType[*ogenerrors.DecodeBodyError](request)
	if !ok {
		return false
	}

	var fields struct {
		Headers cm.WebhookDefinitionRequestHeaders `json:"headers"`
		Topics  json.RawMessage                    `json:"topics"`
	}

	err = json.Unmarshal(body.Body, &fields)
	if err != nil {
		return false
	}

	var issues []webhookValidationIssue

	for i, header := range fields.Headers {
		if _, supplied := header.Value.Get(); supplied {
			continue
		}

		received := "undefined"
		if header.Value.IsNull() {
			received = "null"
		}

		issues = append(issues, webhookValidationIssue{
			Name: "invalid_type", Path: []any{"headers", i, "value"},
			Details: fmt.Sprintf(`Invalid input: expected string, received %s at "headers.%d.value"`, received, i),
		})
	}

	if len(issues) == 0 {
		return false
	}

	if fields.Topics == nil {
		issues = append(issues, missingWebhookTopicsIssue())
	}

	return writeWebhookValidationIssues(w, issues)
}

func missingWebhookTopicsIssue() webhookValidationIssue {
	return webhookValidationIssue{Name: "invalid_type", Path: []any{"topics"}, Details: `Invalid input: expected array, received undefined at "topics"`}
}

func writeWebhookValidationIssues(w http.ResponseWriter, issues []webhookValidationIssue) bool {
	response, err := webhookValidationError(issues)
	if err != nil {
		return false
	}

	_ = WriteContentfulManagementResponse(w, response.StatusCode, &response.Response)

	return true
}
