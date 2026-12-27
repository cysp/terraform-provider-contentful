package provider

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
)

// Capture the status before decoding. Only a decoded response establishes absence.
func captureAppInstallationStatus(status *int) cm.RequestOption {
	return cm.WithEditResponse(func(response *http.Response) error {
		*status = response.StatusCode

		return nil
	})
}

func appInstallationErrorDetail(method string, status int, response any, err error) string {
	detail := redactedContentfulErrorDetail(response, err, appInstallationFailureSummary(status, err))
	if status != 0 && err != nil {
		detail = fmt.Sprintf("Contentful returned HTTP %d. %s", status, detail)
	}

	switch {
	case method != http.MethodGet && (status < http.StatusMultipleChoices || status >= http.StatusInternalServerError):
		return detail + " Check the installation before retrying the operation."
	case status == http.StatusUnauthorized:
		return detail + " Check the provider access token."
	case status == http.StatusForbidden:
		return detail + " Check access to the space and environment."
	case method == http.MethodPut && status == http.StatusUnprocessableEntity && err == nil:
		if failure, ok := response.(*cm.ErrorStatusCode); ok {
			if remote, ok := failure.GetError(); ok && remote.Sys.ID == cm.ErrorSysIDValidationFailed {
				return detail + appInstallationValidationHint(remote.Details)
			}
		}
	}

	return detail
}

func appInstallationFailureSummary(status int, err error) string {
	if status != 0 {
		if err != nil {
			return "The provider could not read the response."
		}

		return fmt.Sprintf("Contentful returned HTTP %d.", status)
	}

	if _, ok := errors.AsType[*net.DNSError](err); ok {
		return "The Contentful request failed during DNS resolution."
	}

	if _, ok := errors.AsType[*tls.CertificateVerificationError](err); ok {
		return "The Contentful request failed TLS certificate verification."
	}

	netErr, ok := errors.AsType[net.Error](err)
	if ok && netErr.Timeout() {
		return "The Contentful request timed out."
	}

	return "The provider received no HTTP response. Check the Contentful endpoint and network connection."
}

// Match only known validation shapes. Even a matching parameter key can contain a secret.
func appInstallationValidationHint(raw []byte) string {
	const (
		parameterPathLength = 2
		check               = " Check required parameters, IDs and JSON types against the App Definition."
	)

	var details struct {
		Errors []struct {
			Name string `json:"name"`
			Path []any  `json:"path"`
		} `json:"errors"`
	}

	if json.Unmarshal(raw, &details) != nil {
		return check
	}

	var hints []string

	for _, issue := range details.Errors {
		if len(issue.Path) == 0 || issue.Path[0] != "parameters" {
			continue
		}

		if len(issue.Path) == 1 && issue.Name == "type" {
			return " Contentful expected a JSON object for parameters."
		}

		if len(issue.Path) != parameterPathLength {
			continue
		}

		if key, ok := issue.Path[1].(string); !ok || key == "" {
			continue
		}

		var hint string

		switch issue.Name {
		case "required":
			hint = " A required installation parameter is missing."
		case "type":
			hint = " An installation parameter has the wrong JSON type."
		case "unexpected":
			hint = " An installation parameter is undeclared."
		default:
			continue
		}

		if !slices.Contains(hints, hint) {
			hints = append(hints, hint)
		}
	}

	return strings.Join(hints, "") + check
}
