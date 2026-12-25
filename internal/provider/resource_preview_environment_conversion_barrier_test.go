package provider_test

import (
	"testing"

	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewEnvironmentRequestConversionErrorsStopBeforeAPIRequest(t *testing.T) {
	t.Parallel()

	for name, update := range map[string]bool{"create": false, "update": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			api := &protocolResponses{}
			server := configuredProtocolServer(t, api)
			resourceSchema := PreviewEnvironmentResourceSchema(t.Context())
			priorState := nullResourceDynamicValue(t, resourceSchema)
			configured := previewEnvironmentCheckpointModel(types.StringNull(), types.StringNull(), "Configured")
			planned := previewEnvironmentCheckpointModel(types.StringUnknown(), types.StringUnknown(), "Configured")
			planned.Name = types.StringUnknown()

			var private []byte

			if update {
				prior := previewEnvironmentCheckpointModel(types.StringValue("space/preview"), types.StringValue("preview"), "Prior")
				priorState = resourceModelDynamicValue(t, resourceSchema, prior)
				planned.ID = prior.ID
				planned.PreviewEnvironmentID = prior.PreviewEnvironmentID
				configured.PreviewEnvironmentID = prior.PreviewEnvironmentID
				private = privateVersionBytes(t, 31)
			}

			plan := resourceModelDynamicValue(t, resourceSchema, planned)
			config := resourceModelDynamicValue(t, resourceSchema, configured)
			response, err := server.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
				TypeName: "contentful_preview_environment", PriorState: &priorState, PlannedState: &plan, Config: &config, PlannedPrivate: private,
			})
			require.NoError(t, err)
			api.requireNoRequests(t)
			require.Len(t, response.Diagnostics, 1)
			assert.Equal(t, tfprotov6.DiagnosticSeverityError, response.Diagnostics[0].Severity)
			assert.Equal(t, "Unexpected unknown string", response.Diagnostics[0].Summary)
			assert.Equal(t, tftypes.NewAttributePath().WithAttributeName("name"), response.Diagnostics[0].Attribute)
		})
	}
}
