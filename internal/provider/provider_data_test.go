//nolint:testpackage // The shared version offset is private to a provider configuration.
package provider

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProviderConfigurationScopesEditorInterfaceVersions(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	configure := func() resource.ConfigureRequest {
		t.Helper()

		implementation := New("test")

		var schema provider.SchemaResponse
		implementation.Schema(ctx, provider.SchemaRequest{}, &schema)
		require.Empty(t, schema.Diagnostics)

		config := tfsdk.Plan{Schema: schema.Schema}
		require.Empty(t, config.Set(ctx, ContentfulProviderModel{
			URL: types.StringValue("https://example.invalid"), AccessToken: types.StringValue("test"),
		}))

		var response provider.ConfigureResponse
		implementation.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config(config)}, &response)
		require.Empty(t, response.Diagnostics)
		require.NotNil(t, response.ResourceData)

		return resource.ConfigureRequest{ProviderData: response.ResourceData}
	}

	first := configure()

	var (
		contentType         contentTypeResource
		editor, otherEditor editorInterfaceResource
		response            resource.ConfigureResponse
	)

	contentType.Configure(ctx, first, &response)
	editor.Configure(ctx, first, &response)
	otherEditor.Configure(ctx, configure(), &response)
	require.Empty(t, response.Diagnostics)

	// Reactivating a Content Type advances the Editor Interface version only
	// for the resources sharing that provider configuration.
	require.NotNil(t, contentType.providerData.editorInterfaceVersionOffset)
	require.NotNil(t, editor.providerData.editorInterfaceVersionOffset)
	require.NotNil(t, otherEditor.providerData.editorInterfaceVersionOffset)
	contentType.providerData.editorInterfaceVersionOffset.Increment("space", "environment", "article")
	assert.Equal(t, 1, editor.providerData.editorInterfaceVersionOffset.Get("space", "environment", "article"))
	assert.Zero(t, otherEditor.providerData.editorInterfaceVersionOffset.Get("space", "environment", "article"))
}

func TestResourceConfigurePreservesDataWhenAbsentOrInvalid(t *testing.T) {
	t.Parallel()

	prior := ContentfulProviderData{client: &cm.Client{}, editorInterfaceVersionOffset: &EditorInterfaceVersionOffsets{}}
	editor := editorInterfaceResource{providerData: prior}

	var absent resource.ConfigureResponse
	editor.Configure(t.Context(), resource.ConfigureRequest{}, &absent)
	require.Empty(t, absent.Diagnostics)
	assert.Same(t, prior.client, editor.providerData.client)
	assert.Same(t, prior.editorInterfaceVersionOffset, editor.providerData.editorInterfaceVersionOffset)

	var invalid resource.ConfigureResponse
	editor.Configure(t.Context(), resource.ConfigureRequest{ProviderData: "invalid"}, &invalid)
	require.Len(t, invalid.Diagnostics.Errors(), 1)
	assert.Equal(t, "Invalid provider data", invalid.Diagnostics[0].Summary())
	assert.Same(t, prior.client, editor.providerData.client)
	assert.Same(t, prior.editorInterfaceVersionOffset, editor.providerData.editorInterfaceVersionOffset)
}
