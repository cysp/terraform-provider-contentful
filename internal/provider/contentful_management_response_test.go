//nolint:testpackage // The package-private CMA response classifier is intentionally tested through its interface.
package provider

import (
	"context"
	"net/http"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestResourceReadFailureRetainsState(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		response any
		err      error
		detail   string
	}{
		"forbidden": {
			response: &cm.ErrorStatusCode{
				StatusCode: http.StatusForbidden,
				Response:   cm.NewErrorApplicationJSONError(cm.Error{Sys: cm.NewErrorSys("AccessDenied")}),
			},
			detail: "Error: AccessDenied",
		},
		"transport failure": {
			err:    context.DeadlineExceeded,
			detail: "context deadline exceeded",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			var resp resource.ReadResponse

			resp.State.Schema = TeamResourceSchema(ctx)
			diags := resp.State.Set(ctx, &TeamModel{
				ID: types.StringValue("org/team"), OrganizationID: types.StringValue("org"), TeamID: types.StringValue("team"),
				Name: types.StringValue("Prior"), Description: types.StringNull(), Timeouts: TimeoutsNull(),
			})
			require.False(t, diags.HasError(), diags.Errors())

			prior := resp.State.Raw

			handleResourceReadFailure(ctx, &resp, test.response, test.err, "Failed to read team")

			assert.Equal(t, diag.Diagnostics{diag.NewErrorDiagnostic("Failed to read team", test.detail)}, resp.Diagnostics)
			assert.True(t, prior.Equal(resp.State.Raw))
		})
	}
}
