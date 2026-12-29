package integration_tests_test

import (
	"net/http"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppSigningSecretClientTreatsRedactedValueAsOpaqueMetadata(t *testing.T) {
	t.Parallel()

	responseBody := testJSON(map[string]any{
		"sys": map[string]any{
			"type":          "AppSigningSecret",
			"organization":  map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Organization", "id": "organization-id"}},
			"appDefinition": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "AppDefinition", "id": "app-definition-id"}},
		},
		"redactedValue": "changed-redaction-format",
	})

	const endpoint = "/organizations/organization-id/app_definitions/app-definition-id/signing_secret"

	t.Run("read", func(t *testing.T) {
		t.Parallel()

		client := testSingleRequestClient(t, http.StatusOK, "application/json", responseBody, func(r *http.Request, body []byte) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, endpoint, r.URL.RequestURI())
			assert.Empty(t, body)
		})
		response, err := client.GetAppSigningSecret(t.Context(), cm.GetAppSigningSecretParams{OrganizationID: "organization-id", AppDefinitionID: "app-definition-id"})
		require.NoError(t, err)

		secret, ok := response.(*cm.AppSigningSecret)
		require.True(t, ok, "expected an AppSigningSecret, got %T", response)
		require.NotNil(t, secret)
		assert.Equal(t, "changed-redaction-format", secret.RedactedValue)
	})

	t.Run("create", func(t *testing.T) {
		t.Parallel()

		client := testSingleRequestClient(t, http.StatusCreated, "application/json", responseBody, func(r *http.Request, body []byte) {
			assert.Equal(t, http.MethodPut, r.Method)
			assert.Equal(t, endpoint, r.URL.RequestURI())
			assert.JSONEq(t, testJSON(map[string]any{"value": strings.Repeat("s", 64)}), string(body))
		})
		response, err := client.PutAppSigningSecret(t.Context(), &cm.AppSigningSecretRequestData{Value: strings.Repeat("s", 64)}, cm.PutAppSigningSecretParams{OrganizationID: "organization-id", AppDefinitionID: "app-definition-id"})
		require.NoError(t, err)

		secret, ok := response.(*cm.AppSigningSecretStatusCode)
		require.True(t, ok, "expected an AppSigningSecretStatusCode, got %T", response)
		require.NotNil(t, secret)
		assert.Equal(t, http.StatusCreated, secret.StatusCode)
		assert.Equal(t, "changed-redaction-format", secret.Response.RedactedValue)
	})
}
