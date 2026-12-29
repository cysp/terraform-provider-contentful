package provider_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/stretchr/testify/require"
)

func TestAccPersonalAccessTokenResourceRevocationConflict(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		replace     bool
		createFirst bool
	}{
		"destroy":               {},
		"destroy before create": {replace: true},
		"create before destroy": {replace: true, createFirst: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			runtime := newTerraformTestRuntime(t)
			server := newTestCMAServer(t)
			recorder := newCMARequestRecorder(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut {
					_ = cmt.WriteContentfulManagementErrorResponse(w, http.StatusConflict, "Conflict", nil, nil)

					return
				}

				server.ServeHTTP(w, r)
			}))
			api := httptest.NewServer(recorder)
			t.Cleanup(api.Close)
			runtime.providerURL = api.URL

			config := func(tokenName string) string {
				return fmt.Sprintf(`
resource "contentful_personal_access_token" "test" {
  name   = %q
  scopes = ["content_management_read"]
  lifecycle { create_before_destroy = %t }
}
`, tokenName, test.createFirst)
			}
			run := func(args ...string) {
				t.Helper()
				output, err := runtime.run(t.Context(), args...)
				require.NoError(t, err, output)
			}

			runtime.writeConfig(t, config("original"))
			run("apply", "-auto-approve", "-input=false", "-no-color")

			if test.replace {
				runtime.writeConfig(t, config("replacement"))
			} else {
				runtime.writeConfig(t, "")
			}

			plan := func() {
				t.Helper()
				recorder.reset()
				run("plan", "-input=false", "-no-color", "-out=retry.tfplan")
			}

			plan()

			reads := recorder.allRequests()
			require.Len(t, reads, 1)
			require.Equal(t, http.MethodGet, reads[0].method)

			const collection = "/users/me/access_tokens"

			oldPath := reads[0].path
			oldID := strings.TrimPrefix(oldPath, collection+"/")

			applyConflict := func() {
				t.Helper()
				recorder.reset()

				output, err := runtime.run(t.Context(), "apply", "-no-color", "retry.tfplan")
				require.Error(t, err, output)
				require.Contains(t, output, fmt.Sprintf("Failed to revoke personal access token (ID %q)", oldID))
				require.Contains(t, output, "Contentful returned HTTP 409.")
				require.Len(t, recorder.matchingRequests(http.MethodPut, oldPath+"/revoked"), 1)
				require.Empty(t, recorder.matchingRequests(http.MethodGet, ""))
			}

			applyConflict()

			if test.createFirst {
				require.Len(t, recorder.allRequests(), 2)
				require.Equal(t, http.MethodPost, recorder.allRequests()[0].method)
			} else {
				require.Len(t, recorder.allRequests(), 1)
			}

			// A fresh plan must still read the old token, even if it is deposed.
			plan()
			require.Len(t, recorder.matchingRequests(http.MethodGet, oldPath), 1)
			applyConflict()
			require.Len(t, recorder.allRequests(), 1)

			// Simulate revocation outside Terraform while PUT still returns 409.
			response, err := server.Handler().RevokePersonalAccessToken(t.Context(), cm.RevokePersonalAccessTokenParams{AccessTokenID: oldID})
			require.NoError(t, err)
			require.IsType(t, &cm.PersonalAccessTokenStatusCode{}, response)

			plan()
			require.Len(t, recorder.matchingRequests(http.MethodGet, oldPath), 1)

			recorder.reset()
			run("apply", "-no-color", "retry.tfplan")

			if test.replace && !test.createFirst {
				require.Len(t, recorder.allRequests(), 1)
				require.Len(t, recorder.matchingRequests(http.MethodPost, collection), 1)
			} else {
				require.Empty(t, recorder.allRequests())
			}

			run("plan", "-detailed-exitcode", "-input=false", "-no-color")
		})
	}
}
