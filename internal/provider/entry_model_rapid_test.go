package provider_test

import (
	"encoding/json"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/cysp/terraform-provider-contentful/internal/provider/testdata"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestEntryFieldRequestProperties(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	rapid.Check(t, func(t *rapid.T) {
		fields := rapid.MapOfN(
			testdata.AlphanumericStringOfN(1, 10),
			rapid.OneOf(
				rapid.Map(rapid.MapOfN(testdata.AlphanumericStringOfN(1, 8), rapid.OneOf(testdata.NormalizedJSONValue(), rapid.Just(jsontypes.NewNormalizedNull())), 0, 4), NewTypedMap),
				rapid.Just(NewTypedMapNull[jsontypes.Normalized]()),
			),
			0, 5,
		).Draw(t, "fields")
		model := EntryModel{Fields: NewTypedMap(fields)}

		request, diags := model.ToEntryRequest(ctx)
		if diags.HasError() {
			t.Fatalf("ToEntryRequest failed: %v", diags.Errors())
		}

		// A one-way wire oracle also detects faults that a matching response
		// conversion could undo. Terraform null omits a field; JSON null stays.
		expected := make(cm.EntryFields)

		for name, value := range fields {
			if value.IsNull() {
				continue
			}

			localized := map[string]json.RawMessage{}

			for locale, element := range value.Elements() {
				if !element.IsNull() {
					localized[locale] = json.RawMessage(element.ValueString())
				}
			}

			encoded, err := json.Marshal(localized)
			if err != nil {
				t.Fatal(err)
			}

			expected[name] = jx.Raw(encoded)
		}

		assert.Equal(t, cm.NewOptEntryFields(expected), request.Fields)
	})
}

func TestEntryModelRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	rapid.Check(t, func(trial *rapid.T) {
		spaceID := testdata.AlphanumericStringOfN(1, 10).Draw(trial, "spaceID")
		environmentID := testdata.AlphanumericStringOfN(1, 10).Draw(trial, "environmentID")
		contentTypeID := testdata.AlphanumericStringOfN(1, 10).Draw(trial, "contentTypeID")
		entryID := testdata.AlphanumericStringOfN(1, 10).Draw(trial, "entryID")

		model := testdata.EntryModel(spaceID, environmentID, contentTypeID, entryID).Draw(trial, "model")

		entryRequest, diags := model.ToEntryRequest(ctx)
		if diags.HasError() {
			trial.Fatalf("ToEntryRequest failed: %v", diags.Errors())
		}

		entry := cmt.NewEntryFromRequest(
			model.SpaceID.ValueString(),
			model.EnvironmentID.ValueString(),
			model.ContentTypeID.ValueString(),
			model.EntryID.ValueString(),
			&entryRequest,
		)

		result, diags := NewEntryResourceModelFromResponse(ctx, entry)
		if diags.HasError() {
			trial.Fatalf("NewEntryResourceModelFromResponse failed: %v", diags.Errors())
		}

		assert.Equal(trial, canonicalEntryFields(t, model.Fields), canonicalEntryFields(t, result.Fields))
		model.Fields = result.Fields
		assert.Equal(trial, model, result)
	})
}

func canonicalEntryFields(t *testing.T, fields TypedMap[TypedMap[jsontypes.Normalized]]) map[string]map[string]jx.Raw {
	t.Helper()
	require.False(t, fields.IsNull() || fields.IsUnknown())

	canonical := make(map[string]map[string]jx.Raw, len(fields.Elements()))
	for fieldID, translations := range fields.Elements() {
		require.False(t, translations.IsNull() || translations.IsUnknown())

		locales := make(map[string]jx.Raw, len(translations.Elements()))
		for locale, value := range translations.Elements() {
			require.False(t, value.IsNull() || value.IsUnknown())
			locales[locale] = canonicalModelJSON(t, jx.Raw(value.ValueString()))
		}

		canonical[fieldID] = locales
	}

	return canonical
}
