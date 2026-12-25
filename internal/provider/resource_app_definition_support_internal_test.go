package provider

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func appDefinitionTestResource(t *testing.T, method, expectedBody, responseBody string) (*appDefinitionResource, *atomic.Int64) {
	t.Helper()

	var calls atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		assert.Equal(t, method, r.Method)
		assert.Empty(t, r.Header.Values("X-Contentful-Version"))

		expectedPath := "/organizations/org/app_definitions"
		if method == http.MethodPut {
			expectedPath += "/app"
		}

		assert.Equal(t, expectedPath, r.URL.Path)

		body, err := io.ReadAll(r.Body)
		if !assert.NoError(t, err) {
			return
		}

		assert.JSONEq(t, expectedBody, string(body))
		w.Header().Set("Content-Type", "application/json")

		if method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		}

		fmt.Fprint(w, responseBody)
	}))
	t.Cleanup(server.Close)
	client, err := cm.NewClient(server.URL, cm.NewAccessTokenSecuritySource("test-token"))
	require.NoError(t, err)

	return &appDefinitionResource{providerData: ContentfulProviderData{client: client}}, &calls
}

func applyAppDefinitionMutation(
	t *testing.T, implementation *appDefinitionResource, method string,
	plan tfsdk.Plan, config tfsdk.Config, prior tfsdk.State,
) (tfsdk.State, diag.Diagnostics) {
	t.Helper()

	schema := resourceIdentitySchema(appDefinitionIdentityAttributeNames())
	identity := &tfsdk.ResourceIdentity{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(t.Context()), nil)}

	if method == http.MethodPost {
		response := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}, Identity: identity}
		implementation.Create(t.Context(), resource.CreateRequest{Plan: plan, Config: config}, &response)

		return response.State, response.Diagnostics
	}

	require.Equal(t, http.MethodPut, method)

	response := resource.UpdateResponse{State: prior, Identity: identity}
	implementation.Update(t.Context(), resource.UpdateRequest{Plan: plan, Config: config, State: prior}, &response)

	return response.State, response.Diagnostics
}
