package provider_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func personalAccessTokenFailureHandler(method string, status int, code string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{
			"sys":    map[string]any{"type": "PersonalAccessToken", "id": "token-id"},
			"name":   "test",
			"scopes": []string{"content_management_read"},
		}
		responseStatus := http.StatusOK

		switch {
		case r.Method == http.MethodPost:
			responseStatus = http.StatusCreated
			body["token"] = "PAT_SECRET_VALUE"
		case r.Method == method && status == http.StatusOK:
			// The timestamp parser includes the rejected value in its error.
			body["revokedAt"] = "PAT_SECRET_TIMESTAMP"
		case r.Method == method:
			responseStatus = status
			body = map[string]any{
				"sys":     map[string]any{"type": "Error", "id": code},
				"message": "PAT_SECRET_MESSAGE",
				"details": map[string]any{"reason": "PAT_SECRET_DETAILS"},
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(responseStatus)
		_, _ = w.Write([]byte(testJSON(body)))
	}
}

func TestAccPersonalAccessTokenResourceFailureRedaction(t *testing.T) {
	t.Parallel()

	const (
		readSummary    = `Failed to read personal access token (ID "token-id")`
		revokeSummary  = `Failed to revoke personal access token (ID "token-id")`
		missingSummary = `Personal access token not found (ID "token-id")`
	)

	for name, test := range map[string]struct {
		method  string
		status  int
		code    string
		summary string
	}{
		"read forbidden":   {method: http.MethodGet, status: http.StatusForbidden, code: "AccessDenied", summary: readSummary},
		"read missing":     {method: http.MethodGet, status: http.StatusNotFound, code: "NotFound", summary: readSummary},
		"read malformed":   {method: http.MethodGet, status: http.StatusOK, summary: readSummary},
		"revoke conflict":  {method: http.MethodPut, status: http.StatusConflict, code: "PAT_SECRET_CODE", summary: revokeSummary},
		"revoke missing":   {method: http.MethodPut, status: http.StatusNotFound, code: "NotFound", summary: missingSummary},
		"revoke malformed": {method: http.MethodPut, status: http.StatusOK, summary: revokeSummary},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			runtime := newTerraformTestRuntime(t)
			server := httptest.NewServer(personalAccessTokenFailureHandler(test.method, test.status, test.code))
			t.Cleanup(server.Close)

			runtime.providerURL = server.URL
			runtime.logPath = filepath.Join(runtime.workingDirectory, "provider.log")
			runtime.writeConfig(t, `
resource "contentful_personal_access_token" "test" {
  name   = "test"
  scopes = ["content_management_read"]
}
`)

			output, err := runtime.run(t.Context(), "apply", "-auto-approve", "-input=false", "-no-color")
			require.NoError(t, err, output)
			assert.NotContains(t, output, "PAT_SECRET_")

			if test.method == http.MethodGet {
				output, err = runtime.run(t.Context(), "plan", "-input=false", "-no-color")
			} else {
				output, err = runtime.run(t.Context(), "destroy", "-auto-approve", "-input=false", "-no-color")
			}

			if test.status == http.StatusNotFound {
				require.NoError(t, err, output)
			} else {
				require.Error(t, err, output)
			}

			assert.Contains(t, output, test.summary)
			assert.NotContains(t, output, "PAT_SECRET_")

			logOutput, err := os.ReadFile(runtime.logPath)
			require.NoError(t, err)

			logs := string(logOutput)
			assert.Contains(t, logs, "personal_access_token.read")

			if test.method == http.MethodPut {
				assert.Contains(t, logs, "personal_access_token.delete")
			}

			assert.NotContains(t, logs, "PAT_SECRET_")
		})
	}
}
