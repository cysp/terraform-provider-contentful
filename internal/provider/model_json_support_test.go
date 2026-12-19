package provider_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// Keep a raw seed alongside typed fixtures because marshaling compacts
// embedded JSON. Every seed must reach the same checks as generated models.
func fuzzModelRoundTrip[T any](f *testing.F, corpus []T, raw []byte, check func(context.Context, rapid.TB, T)) {
	f.Helper()

	addSeed := func(data []byte) T {
		var decoded T

		require.NoError(f, json.Unmarshal(data, &decoded))
		f.Add(data)

		return decoded
	}

	for _, response := range corpus {
		// A decoder can silently drop an optional field before the model
		// and its expected request both see the decoded value.
		decoded := addSeed([]byte(testJSON(&response)))
		require.Equal(f, response, decoded)
	}

	addSeed(raw)

	f.Fuzz(func(t *testing.T, data []byte) {
		var input T

		err := json.Unmarshal(data, &input)
		if err != nil {
			t.Skip()
		}

		check(t.Context(), t, input)
	})
}

// Compare opaque JSON independently of provider normalization. UseNumber keeps
// numeric tokens exact; only object representation and string escaping change.
// Nil remains absent, distinct from JSON null and empty objects or arrays.
func canonicalModelJSON(t rapid.TB, value jx.Raw) jx.Raw {
	t.Helper()

	if value == nil {
		return nil
	}

	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()

	var decoded any

	require.NoError(t, decoder.Decode(&decoded))

	var trailing any

	require.ErrorIs(t, decoder.Decode(&trailing), io.EOF)

	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)

	return encoded
}

// The generators use json.Marshal. Return projected JSON to that spelling
// before comparing the models, preserving Terraform null and unknown.
func canonicalModelJSONValue(t *rapid.T, value jsontypes.Normalized) jsontypes.Normalized {
	t.Helper()

	if value.IsNull() || value.IsUnknown() {
		return value
	}

	return jsontypes.NewNormalizedValue(string(canonicalModelJSON(t, jx.Raw(value.ValueString()))))
}

func canonicalAppDefinitionParameters(t rapid.TB, parameters cm.OptAppDefinitionParameters) cm.OptAppDefinitionParameters {
	t.Helper()

	canonicalParameters := func(values []cm.AppDefinitionParameter) []cm.AppDefinitionParameter {
		values = slices.Clone(values)
		for index := range values {
			values[index].Default = canonicalModelJSON(t, values[index].Default)
			values[index].Options = slices.Clone(values[index].Options)

			for optionIndex := range values[index].Options {
				values[index].Options[optionIndex] = canonicalModelJSON(t, values[index].Options[optionIndex])
			}
		}

		return values
	}
	parameters.Value.Installation = canonicalParameters(parameters.Value.Installation)
	parameters.Value.Instance = canonicalParameters(parameters.Value.Instance)

	return parameters
}
