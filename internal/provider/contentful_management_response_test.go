//nolint:testpackage // The package-private CMA response classifier is intentionally tested through its interface.
package provider

import (
	"context"
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
)

type testStatusCodeResponse int

func (response testStatusCodeResponse) GetStatusCode() int {
	return int(response)
}

func TestContentfulResponseIsNotFound(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response any
		expected bool
	}{
		"not found": {
			response: testStatusCodeResponse(http.StatusNotFound),
			expected: true,
		},
		"other status": {
			response: testStatusCodeResponse(http.StatusConflict),
		},
		"non-status response": {
			response: struct{}{},
		},
		"nil response": {},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, contentfulResponseIsNotFound(test.response))
		})
	}
}

func TestDeleteResponseDiagnostics(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		response any
		err      error
		want     diag.Diagnostics
	}{
		"deleted": {response: &cm.NoContent{}},
		"already deleted": {
			response: &cm.ErrorStatusCode{
				StatusCode: http.StatusNotFound,
				Response:   cm.NewErrorApplicationJSONError(cm.Error{Sys: cm.NewErrorSys(cm.ErrorSysIDNotFound)}),
			},
			want: diag.Diagnostics{diag.NewWarningDiagnostic("Already deleted", "Error: NotFound")},
		},
		"conflict": {
			response: &cm.ErrorStatusCode{
				StatusCode: http.StatusConflict,
				Response:   cm.NewErrorApplicationJSONError(cm.Error{Sys: cm.NewErrorSys(cm.ErrorSysIDVersionMismatch)}),
			},
			want: diag.Diagnostics{diag.NewErrorDiagnostic("Delete failed", "Error: VersionMismatch\n\nContentful rejected the request because its version precondition was not satisfied.")},
		},
		"transport failure": {
			err:  context.DeadlineExceeded,
			want: diag.Diagnostics{diag.NewErrorDiagnostic("Delete failed", "context deadline exceeded")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := deleteResponseDiagnostics(test.response, test.err, "Already deleted", "Delete failed")
			assert.Equal(t, test.want, got)
		})
	}
}
