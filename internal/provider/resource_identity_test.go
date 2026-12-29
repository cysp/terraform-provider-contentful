package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceImportIdentity(t *testing.T) {
	t.Parallel()

	protocol, err := makeTestAccProtoV6ProviderFactories()["contentful"]()
	require.NoError(t, err)
	schemas, err := protocol.GetResourceIdentitySchemas(t.Context(), &tfprotov6.GetResourceIdentitySchemasRequest{})
	require.NoError(t, err)
	require.Empty(t, schemas.Diagnostics)

	for _, test := range readEndpointCases(t) {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resourceName := "contentful_" + test.name
			schema := schemas.IdentitySchemas[resourceName]
			require.NotNil(t, schema)
			require.Len(t, schema.IdentityAttributes, len(test.identity))

			for _, attribute := range schema.IdentityAttributes {
				require.Contains(t, test.identity, attribute.Name)
				assert.Equal(t, tftypes.String, attribute.Type, attribute.Name)
				assert.True(t, attribute.RequiredForImport, attribute.Name)
				assert.False(t, attribute.OptionalForImport, attribute.Name)
			}

			for name, request := range map[string]*tfprotov6.ImportResourceStateRequest{
				"id": {TypeName: resourceName, ID: test.id},
				"identity": {TypeName: resourceName, Identity: &tfprotov6.ResourceIdentityData{
					IdentityData: &tfprotov6.DynamicValue{JSON: []byte(testJSON(test.identity))},
				}},
			} {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					response, err := protocol.ImportResourceState(t.Context(), request)
					require.NoError(t, err)
					require.Empty(t, response.Diagnostics)
					require.Len(t, response.ImportedResources, 1)
					imported := response.ImportedResources[0]
					require.Equal(t, resourceName, imported.TypeName)
					assertProtocolIdentity(t, imported.Identity, test.identity)

					require.NotNil(t, imported.State)
					raw, err := imported.State.Unmarshal(test.schema.Type().TerraformType(t.Context()))
					require.NoError(t, err)

					var attributes map[string]tftypes.Value
					require.NoError(t, raw.As(&attributes))

					for key, expected := range test.identity {
						assert.Equal(t, tftypes.NewValue(tftypes.String, expected), attributes[key], key)
					}

					// The first refresh has only the imported state, before defaults or configuration.
					test.checkAbsentRead(t, &tfprotov6.ReadResourceRequest{
						TypeName: resourceName, CurrentState: imported.State, CurrentIdentity: imported.Identity, Private: imported.Private,
					}, test.identity)
				})
			}
		})
	}
}
