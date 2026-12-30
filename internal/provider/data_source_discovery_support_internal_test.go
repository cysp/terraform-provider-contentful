package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests access Read implementations directly to assert that errors never
// publish partial state. Raw HTTP fixtures are independent of CMA constructors.
type discoveryTestFamily struct {
	name                  string
	singular              func() datasource.DataSource
	plural                func() datasource.DataSource
	scopes                map[string]any
	idAttribute           string
	singularID            string
	pluralID              string
	referencePath         []string
	referenceAttribute    string
	collection            string
	endpoint              string
	organization          string
	expected              string
	preserveResponseOrder bool
}

var irregularDiscoveryIDs = map[string]string{
	"empty": "", "dot": ".", "double dot": "..", "slash": "a/b",
}

var invalidDiscoveryIDs = []struct {
	name    string
	value   any
	summary string
}{
	{"null", nil, "Unresolved ID"},
	{"unknown", tftypes.UnknownValue, "Unresolved ID"},
	{"empty", "", "Invalid ID"},
	{"dot", ".", "Invalid ID"},
	{"double dot", "..", "Invalid ID"},
	{"slash", "a/b", "Invalid ID"},
}

func discoveryTestFamilies() []discoveryTestFamily {
	return []discoveryTestFamily{
		{
			name:     "space",
			singular: NewSpaceDataSource, plural: NewSpacesDataSource,
			scopes: map[string]any{}, idAttribute: "space_id", collection: "spaces",
			endpoint: "/spaces", organization: "org",
			singularID: "item-b", pluralID: "organizations/org/spaces",
			referencePath: []string{"sys", "organization", "sys"}, referenceAttribute: "organization_id",
			expected: testJSON(map[string]any{"space_id": "item-b", "name": "Second", "organization_id": "org"}),
		},
		{
			name:     "environment",
			singular: NewEnvironmentDataSource, plural: NewEnvironmentsDataSource,
			scopes: map[string]any{"space_id": "space"}, idAttribute: "environment_id", collection: "environments",
			endpoint:   "/spaces/space/environments",
			singularID: "space/item-b", pluralID: "space",
			referencePath: []string{"sys", "aliasedEnvironment", "sys"}, referenceAttribute: "aliased_environment_id",
			expected: testJSON(map[string]any{
				"environment_id":         "item-b",
				"name":                   "Second",
				"status":                 "queued",
				"aliased_environment_id": "target",
			}),
		},
		{
			name:     "environment_alias",
			singular: NewEnvironmentAliasDataSource, plural: NewEnvironmentAliasesDataSource,
			scopes: map[string]any{"space_id": "space"}, idAttribute: "environment_alias_id", collection: "environment_aliases",
			endpoint:   "/spaces/space/environment_aliases",
			singularID: "space/item-b", pluralID: "space",
			referencePath: []string{"environment", "sys"}, referenceAttribute: "target_environment_id",
			expected: testJSON(map[string]any{"environment_alias_id": "item-b", "target_environment_id": "target"}),
		},
		{
			name:     "locale",
			singular: NewLocaleDataSource, plural: NewLocalesDataSource,
			scopes: map[string]any{"space_id": "space", "environment_id": "master"}, idAttribute: "locale_id", collection: "locales",
			endpoint:   "/spaces/space/environments/master/locales",
			singularID: "space/master/item-b", pluralID: "space/master",
			expected: testJSON(map[string]any{
				"locale_id":              "item-b",
				"name":                   "Second",
				"code":                   "en-GB",
				"default":                true,
				"fallback_code":          nil,
				"optional":               false,
				"content_management_api": true,
				"content_delivery_api":   false,
			}),
		},
		{
			name:     "role",
			singular: NewRoleDataSource, plural: NewRolesDataSource,
			scopes: map[string]any{"space_id": "space"}, idAttribute: "role_id", collection: "roles",
			endpoint: "/spaces/space/roles", preserveResponseOrder: true,
			singularID: "space/item-b", pluralID: "space",
			expected: testJSON(map[string]any{
				"role_id":     "item-b",
				"name":        "Second",
				"description": nil,
				"permissions": map[string]any{"ContentDelivery": []any{"all"}, "ContentModel": []any{"read", "read"}, "Tags": []any{}},
				"policies": []any{
					map[string]any{"actions": []any{"all"}, "constraint": "{\"a\":[1,2],\"z\":1}", "effect": "allow"},
					map[string]any{"actions": []any{"read", "read"}, "constraint": nil, "effect": "deny"},
				},
			}),
		},
	}
}

func discoveryFixture(t *testing.T, family string) string {
	t.Helper()

	body, err := os.ReadFile("testdata/discovery/" + family + ".json")
	require.NoError(t, err)

	return strings.TrimSpace(string(body))
}

func discoveryReadTest(ctx context.Context, t *testing.T, factory func() datasource.DataSource, inputs map[string]any, transport http.RoundTripper) datasource.ReadResponse {
	t.Helper()

	implementation := factory()

	var schemaResponse datasource.SchemaResponse
	implementation.Schema(ctx, datasource.SchemaRequest{}, &schemaResponse)
	require.False(t, schemaResponse.Diagnostics.HasError(), schemaResponse.Diagnostics)
	schema := schemaResponse.Schema

	values := make(map[string]tftypes.Value, len(schema.Attributes))
	for name, attribute := range schema.Attributes {
		values[name] = tftypes.NewValue(attribute.GetType().TerraformType(ctx), inputs[name])
	}

	client, err := cm.NewClient("https://example.invalid/base?tenant=test&limit=1", cm.NewAccessTokenSecuritySource("synthetic-token"), cm.WithClient(&http.Client{Transport: transport}))
	require.NoError(t, err)

	configurable, ok := implementation.(datasource.DataSourceWithConfigure)
	require.True(t, ok)

	var configureResponse datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: ContentfulProviderData{client: client}}, &configureResponse)
	require.False(t, configureResponse.Diagnostics.HasError(), configureResponse.Diagnostics)

	response := datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	implementation.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(schema.Type().TerraformType(ctx), values)}}, &response)

	return response
}

func checkCancelledDiscoveryRead(t *testing.T, factory func() datasource.DataSource, inputs map[string]any, body, summary string) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	count := 0
	response := discoveryReadTest(ctx, t, factory, inputs, roundTripFunc(func(request *http.Request) (*http.Response, error) {
		count++

		cancel()

		return discoveryHTTPResponse(request, http.StatusOK, body), nil
	}))
	assert.Equal(t, 1, count)
	assert.True(t, response.State.Raw.IsNull())
	require.Len(t, response.Diagnostics, 1)
	assert.Equal(t, summary, response.Diagnostics[0].Summary())
	assert.Equal(t, context.Canceled.Error(), response.Diagnostics[0].Detail())
	assert.True(t, response.Diagnostics.HasError())
}

func discoveryHTTPResponse(request *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: request}
}

func discoveryOffsetQuery(family string, skip int) url.Values {
	if family == "role" && skip == 0 {
		return url.Values{"limit": {"100"}}
	}

	return url.Values{"skip": {strconv.Itoa(skip)}, "limit": {"100"}}
}

func discoveryPage(skip, limit, total int, items ...string) string {
	documents := make([]json.RawMessage, len(items))
	for i, item := range items {
		documents[i] = json.RawMessage(item)
	}

	return testJSON(map[string]any{
		"sys":   map[string]any{"type": "Array"},
		"skip":  skip,
		"limit": limit,
		"total": total,
		"items": documents,
	})
}

func discoveryStateAttribute(t *testing.T, response datasource.ReadResponse, name string, expected string) {
	t.Helper()

	var attributes map[string]tftypes.Value
	require.NoError(t, response.State.Raw.As(&attributes))
	actual, exists := attributes[name]
	require.True(t, exists)

	var value any
	require.NoError(t, json.Unmarshal([]byte(expected), &value))
	assert.Equal(t, value, discoveryPlainValue(t, actual), name)
}

func discoveryPlainValue(t *testing.T, value tftypes.Value) any {
	t.Helper()

	if value.IsNull() {
		return nil
	}

	switch value.Type().(type) {
	case tftypes.Object, tftypes.Map:
		var fields map[string]tftypes.Value
		require.NoError(t, value.As(&fields))

		result := make(map[string]any, len(fields))
		for name, field := range fields {
			result[name] = discoveryPlainValue(t, field)
		}

		return result
	case tftypes.List:
		var items []tftypes.Value
		require.NoError(t, value.As(&items))

		result := make([]any, 0, len(items))
		for _, item := range items {
			result = append(result, discoveryPlainValue(t, item))
		}

		return result
	default:
		if value.Type().Is(tftypes.String) {
			var result string
			require.NoError(t, value.As(&result))

			return result
		}

		var result bool
		require.NoError(t, value.As(&result))

		return result
	}
}
