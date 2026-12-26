package provider_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewEnvironmentMutationConsistencyErrorCheckpointsResponseStateIdentityAndVersion(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		endpoint        string
		version         string
		method          string
		prior           *PreviewEnvironmentModel
		plan            PreviewEnvironmentModel
		config          PreviewEnvironmentModel
		plannedPrivate  []byte
		expectedID      string
		expectedVersion int
	}{
		"create": {
			method:     http.MethodPost,
			endpoint:   "/spaces/space/preview_environments",
			expectedID: "assigned",
			plan: previewEnvironmentCheckpointModel(
				types.StringUnknown(),
				types.StringUnknown(),
				"Planned",
			),
			config: previewEnvironmentCheckpointModel(
				types.StringNull(),
				types.StringNull(),
				"Planned",
			),
			expectedVersion: 0,
		},
		"update": {
			endpoint: "/spaces/space/preview_environments/preview",
			version:  "0",
			method:   http.MethodPut,
			prior: new(previewEnvironmentCheckpointModel(
				types.StringValue("space/preview"),
				types.StringValue("preview"),
				"Prior",
			)),
			plan: previewEnvironmentCheckpointModel(
				types.StringValue("space/preview"),
				types.StringValue("preview"),
				"Planned",
			),
			config: previewEnvironmentCheckpointModel(
				types.StringNull(),
				types.StringValue("preview"),
				"Planned",
			),
			plannedPrivate:  privateVersionBytes(t, 0),
			expectedID:      "preview",
			expectedVersion: 73,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := &protocolResponses{bodies: []map[string]any{{
				"sys": map[string]any{
					"type": "PreviewEnvironment", "id": test.expectedID, "version": test.expectedVersion,
					"space": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
				},
				"name": "Returned", "description": "", "configurations": []any{},
			}}}
			providerServer := configuredProtocolServer(t, api)
			resourceSchema := PreviewEnvironmentResourceSchema(t.Context())
			plannedState := resourceModelDynamicValue(t, resourceSchema, test.plan)
			configValue := resourceModelDynamicValue(t, resourceSchema, test.config)

			priorState := nullResourceDynamicValue(t, resourceSchema)
			if test.prior != nil {
				priorState = resourceModelDynamicValue(t, resourceSchema, test.prior)
			}

			applyResponse, err := providerServer.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName:       "contentful_preview_environment",
				PriorState:     &priorState,
				PlannedState:   &plannedState,
				Config:         &configValue,
				PlannedPrivate: test.plannedPrivate,
			})
			require.NoError(t, err)
			body := api.requireRequest(t, test.method, test.endpoint, test.version)
			require.JSONEq(t, testJSON(map[string]any{"name": "Planned", "description": "", "configurations": []any{}}), string(body))
			require.Len(t, applyResponse.Diagnostics, 1)
			assert.Equal(t, tfprotov6.DiagnosticSeverityError, applyResponse.Diagnostics[0].Severity)
			assert.Equal(t, "Contentful returned a different content preview platform name", applyResponse.Diagnostics[0].Summary)
			assert.Equal(t, tftypes.NewAttributePath().WithAttributeName("name"), applyResponse.Diagnostics[0].Attribute)

			state := assertMutationTarget(t, resourceSchema, applyResponse, map[string]string{
				"space_id": "space", "preview_environment_id": test.expectedID,
			}, "space/"+test.expectedID)
			assert.Equal(t, tftypes.NewValue(tftypes.String, "Returned"), state["name"])
			assertPreviewEnvironmentPrivateVersion(t, applyResponse.Private, test.expectedVersion)
		})
	}
}

func previewEnvironmentCheckpointModel(id, previewEnvironmentID types.String, name string) PreviewEnvironmentModel {
	return PreviewEnvironmentModel{
		ID:                        id,
		SpaceID:                   types.StringValue("space"),
		PreviewEnvironmentID:      previewEnvironmentID,
		Name:                      types.StringValue(name),
		Description:               types.StringValue(""),
		ContentTypeConfigurations: NewTypedMap(map[string]TypedObject[PreviewEnvironmentContentTypeConfigurationValue]{}),
		Timeouts:                  TimeoutsNull(),
	}
}

func assertPreviewEnvironmentPrivateVersion(t *testing.T, private []byte, expected int) {
	t.Helper()

	var values map[string][]byte
	require.NoError(t, json.Unmarshal(private, &values))
	assert.Equal(t, []byte(strconv.Itoa(expected)), values["version"])
}
