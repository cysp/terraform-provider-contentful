package contentfulmanagement_test

import (
	"encoding/json"
	"maps"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppDefinitionParameterOptionalFields(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		description *string
		required    *bool
		fields      map[string]any
	}{
		"omitted":              {},
		"explicit zero values": {description: new(""), required: new(false), fields: map[string]any{"description": "", "required": false}},
		"description only":     {description: new("Toggle"), fields: map[string]any{"description": "Toggle"}},
		"required only":        {required: new(true), fields: map[string]any{"required": true}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			want := map[string]any{"id": "enabled", "name": "Enabled", "type": "Boolean"}
			maps.Copy(want, test.fields)

			parameter := cm.AppDefinitionParameter{
				ID: "enabled", Name: "Enabled", Type: "Boolean",
				Description: cm.NewOptPointerString(test.description), Required: cm.NewOptPointerBool(test.required),
			}
			encoded, err := parameter.MarshalJSON()
			require.NoError(t, err)
			assert.JSONEq(t, testJSON(want), string(encoded))

			var decoded cm.AppDefinitionParameter
			require.NoError(t, json.Unmarshal([]byte(testJSON(want)), &decoded))
			assert.Equal(t, test.description, decoded.Description.ValueStringPointer())
			assert.Equal(t, test.required, decoded.Required.ValueBoolPointer())
		})
	}
}

func TestLocaleFallbackCodeWireValues(t *testing.T) {
	t.Parallel()

	for name, fallback := range map[string]*string{"clear": nil, "empty": new(""), "set": new("en-US")} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			data := cm.LocaleData{Name: "English", Code: "en-GB", FallbackCode: cm.NewNilPointerString(fallback)}
			locale := cm.Locale{FallbackCode: cm.NewOptNilPointerString(fallback)}

			// Both encoders must include fallbackCode, even when clearing it.
			for _, value := range []json.Marshaler{&data, &locale} {
				encoded, err := value.MarshalJSON()
				require.NoError(t, err)

				var fields map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(encoded, &fields))
				assert.Equal(t, testJSON(fallback), string(fields["fallbackCode"]), "%T", value)
			}

			assert.Equal(t, fallback, data.FallbackCode.ValueStringPointer())
			assert.Equal(t, fallback, locale.FallbackCode.ValueStringPointer())
		})
	}

	var omitted cm.OptNilString
	assert.Nil(t, omitted.ValueStringPointer())
}
