package provider_test

import (
	"net/http"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewEnvironmentCreateEndpointFollowsConfiguredIDOwnership(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		configID        types.String
		planID          types.String
		expectedMethod  string
		expectedPath    string
		expectedVersion string
		expectedNoIO    bool
	}{
		"omitted ID with unknown plan uses generated-ID endpoint": {
			configID:       types.StringNull(),
			planID:         types.StringUnknown(),
			expectedMethod: http.MethodPost,
			expectedPath:   "/spaces/space/preview_environments",
		},
		"omitted ID with carried known plan uses generated-ID endpoint": {
			configID:       types.StringNull(),
			planID:         types.StringValue("prior-response-id"),
			expectedMethod: http.MethodPost,
			expectedPath:   "/spaces/space/preview_environments",
		},
		"configured known ID uses selected-ID endpoint": {
			configID:        types.StringValue("selected-id"),
			planID:          types.StringValue("selected-id"),
			expectedMethod:  http.MethodPut,
			expectedVersion: "0",
			expectedPath:    "/spaces/space/preview_environments/selected-id",
		},
		"configured known ID with unknown plan fails closed": {
			configID:     types.StringValue("selected-id"),
			planID:       types.StringUnknown(),
			expectedNoIO: true,
		},
		"unknown configured ID fails closed": {
			configID:     types.StringUnknown(),
			planID:       types.StringUnknown(),
			expectedNoIO: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := &protocolResponses{}
			server := configuredProtocolServer(t, api)
			resourceSchema := PreviewEnvironmentResourceSchema(t.Context())
			prior := nullResourceDynamicValue(t, resourceSchema)
			plan := previewEnvironmentCreateTestPlan(t, resourceSchema, test.planID)
			config := previewEnvironmentCreateTestPlan(t, resourceSchema, test.configID)
			response, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName: "contentful_preview_environment", PriorState: &prior, PlannedState: &plan, Config: &config,
			})
			require.NoError(t, err)

			if test.expectedNoIO {
				api.requireNoRequests(t)
				require.Len(t, response.Diagnostics, 1)
				assert.Equal(t, tfprotov6.DiagnosticSeverityError, response.Diagnostics[0].Severity)
				assert.Equal(t, tftypes.NewAttributePath().WithAttributeName("preview_environment_id"), response.Diagnostics[0].Attribute)

				return
			}

			body := api.requireRequest(t, test.expectedMethod, test.expectedPath, test.expectedVersion)
			require.JSONEq(t, testJSON(map[string]any{
				"name":        "Preview",
				"description": "",
				"configurations": []any{
					map[string]any{
						"url":        "https://preview.invalid/page",
						"entityType": "ContentType",
						"entityId":   "page",
						"enabled":    true,
					},
				},
			}), string(body))
		})
	}
}

func previewEnvironmentCreateTestPlan(
	t *testing.T,
	resourceSchema schema.Schema,
	previewEnvironmentID types.String,
) tfprotov6.DynamicValue {
	t.Helper()

	model := PreviewEnvironmentModel{
		ID:                   types.StringUnknown(),
		SpaceID:              types.StringValue("space"),
		PreviewEnvironmentID: previewEnvironmentID,
		Name:                 types.StringValue("Preview"),
		Description:          types.StringValue(""),
		ContentTypeConfigurations: NewTypedMap(map[string]TypedObject[PreviewEnvironmentContentTypeConfigurationValue]{
			"page": NewTypedObject(PreviewEnvironmentContentTypeConfigurationValue{
				URL: types.StringValue("https://preview.invalid/page"),
			}),
		}),
		Timeouts: TimeoutsNull(),
	}

	return resourceModelDynamicValue(t, resourceSchema, model)
}
