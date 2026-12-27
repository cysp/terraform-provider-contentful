package provider_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocaleMutationCheckpointsResponseAndVersion(t *testing.T) {
	t.Parallel()

	for name, testcase := range map[string]struct {
		update, missingVersion bool
	}{
		"create/returned version": {},
		"create/missing version":  {missingVersion: true},
		"update/returned version": {update: true},
		"update/missing version":  {update: true, missingVersion: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			sys := map[string]any{
				"type": "Locale", "id": "locale",
				"space":       map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Space", "id": "space"}},
				"environment": map[string]any{"sys": map[string]any{"type": "Link", "linkType": "Environment", "id": "environment"}},
			}
			if !testcase.missingVersion {
				sys["version"] = 9
			}

			api := &protocolResponses{bodies: []map[string]any{{
				"name": "Returned", "code": "en-AU", "fallbackCode": nil,
				"contentDeliveryApi": true, "contentManagementApi": true, "optional": false, "default": false, "sys": sys,
			}}}
			protocol := configuredProtocolServer(t, api)
			model := validLocaleRequestModel()
			model.Name = types.StringValue("Planned")
			model.ID, model.LocaleID, model.Default = types.StringUnknown(), types.StringUnknown(), types.BoolUnknown()
			model.Timeouts = provider.TimeoutsNull()
			schema := provider.LocaleResourceSchema(t.Context())
			prior := nullResourceDynamicValue(t, schema)

			var private []byte

			if testcase.update {
				model.ID, model.LocaleID, model.Default = types.StringValue("space/environment/locale"), types.StringValue("locale"), types.BoolValue(false)
				priorModel := model
				priorModel.Name = types.StringValue("Original")
				prior = resourceModelDynamicValue(t, schema, priorModel)
				// The returned version must be stored, not inferred as 7 + 1.
				private = privateVersionBytes(t, 7)
			}

			plan := resourceModelDynamicValue(t, schema, model)
			applied, err := protocol.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{TypeName: "contentful_locale", PriorState: &prior, PlannedState: &plan, Config: &plan, PlannedPrivate: private})
			require.NoError(t, err)

			var body []byte

			if testcase.update {
				body = api.requireRequest(t, http.MethodPut, "/spaces/space/environments/environment/locales/locale", "7")
			} else {
				body = api.requireRequest(t, http.MethodPost, "/spaces/space/environments/environment/locales", "")
			}

			assert.JSONEq(t, testJSON(map[string]any{
				"name":                 "Planned",
				"code":                 "en-AU",
				"fallbackCode":         nil,
				"contentDeliveryApi":   true,
				"contentManagementApi": true,
				"optional":             false,
			}), string(body))

			expectedDiagnostics := 1
			if testcase.missingVersion {
				expectedDiagnostics++
			}

			require.Len(t, applied.Diagnostics, expectedDiagnostics)
			nameDiagnostic := applied.Diagnostics[expectedDiagnostics-1]
			assert.Equal(t, tfprotov6.DiagnosticSeverityError, nameDiagnostic.Severity)
			assert.Equal(t, tftypes.NewAttributePath().WithAttributeName("name"), nameDiagnostic.Attribute)
			assert.Equal(t, "Contentful returned a different locale name", nameDiagnostic.Summary)
			assert.Equal(t, "Contentful accepted the request but returned a value that differs from the value Terraform applied. Terraform retained the returned value in state rather than substituting the planned value. Review the locale and configuration before applying again.", nameDiagnostic.Detail)
			require.NotNil(t, applied.NewState)
			raw, err := applied.NewState.Unmarshal(schema.Type().TerraformType(t.Context()))
			require.NoError(t, err)

			state := tfsdk.State{Raw: raw, Schema: schema}

			var result provider.LocaleModel
			require.Empty(t, state.Get(t.Context(), &result))
			assert.Equal(t, types.StringValue("Returned"), result.Name)
			assert.Equal(t, types.StringValue("space/environment/locale"), result.ID)
			assertProtocolIdentity(t, applied.NewIdentity, map[string]string{
				"space_id": "space", "environment_id": "environment", "locale_id": "locale",
			})

			var values map[string][]byte
			if len(applied.Private) > 0 {
				require.NoError(t, json.Unmarshal(applied.Private, &values))
			}

			if testcase.missingVersion {
				assert.NotContains(t, values, "version")
				assert.Equal(t, tfprotov6.DiagnosticSeverityError, applied.Diagnostics[0].Severity)
				assert.Equal(t, "Missing locale version", applied.Diagnostics[0].Summary)
			} else {
				assert.Equal(t, []byte("9"), values["version"])
			}
		})
	}
}
