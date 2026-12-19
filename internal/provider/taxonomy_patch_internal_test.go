package provider

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

func TestTaxonomyPatch(t *testing.T) {
	t.Parallel()

	current := cm.TaxonomyConceptSchemeRequest{
		URI:         cm.NewOptNilPointerString(nil),
		PrefLabel:   cm.LocalizedString{"en-US": "Products"},
		Definition:  nullLocalizedString(),
		TopConcepts: []cm.TaxonomyConceptLink{},
		Concepts:    []cm.TaxonomyConceptLink{},
	}

	unchanged, err := taxonomyPatch(current, current)
	require.NoError(t, err)
	require.Empty(t, unchanged)

	desired := current
	desired.PrefLabel = cm.LocalizedString{"en-US": "Product catalog"}

	patch, err := taxonomyPatch(current, desired)
	require.NoError(t, err)
	require.Len(t, patch, 1)
	assert.Equal(t, cm.TaxonomyPatchItemOpAdd, patch[0].Op)
	assert.Equal(t, "/prefLabel", patch[0].Path)
	assert.JSONEq(t, testJSON(map[string]any{"en-US": "Product catalog"}), string(patch[0].Value))
}

func TestTaxonomyPatchComparesJSONMembersStructurally(t *testing.T) {
	t.Parallel()

	current := map[string]json.RawMessage{
		"prefLabel": json.RawMessage(`{"en-US":"Chair","fr-FR":"Chaise"}`),
	}
	desired := map[string]json.RawMessage{
		"prefLabel": json.RawMessage(`{"fr-FR":"Chaise","en-US":"Chair"}`),
	}

	patch, err := taxonomyPatch(current, desired)
	require.NoError(t, err)
	assert.Empty(t, patch)
}

// Construct the expected operations as we choose changes, independently of
// the encoded diff. A desired omission must never clear a current member.
func TestTaxonomyConceptPatchProperties(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		current := completeTaxonomyConceptRequest()
		current.PrefLabel["fr-FR"] = "Chaise"
		current.AltLabels.Value["fr-FR"] = []string{"Siège"}
		desired := cloneTaxonomyConceptRequest(t, current)
		want := map[string]any{}

		if rapid.Bool().Draw(t, "replace preferred label") {
			label := rapid.StringN(0, 16, 64).Draw(t, "label")
			desired.PrefLabel["en-US"] = "new " + label
			want["/prefLabel"] = map[string]string{"en-US": "new " + label, "fr-FR": "Chaise"}
		}

		switch rapid.IntRange(0, 3).Draw(t, "alternative labels") {
		case 0: // Unchanged multi-locale map.
		case 1:
			desired.AltLabels.Reset()
		case 2:
			desired.AltLabels.SetTo(cm.LocalizedStringList{})

			want["/altLabels"] = map[string]any{}
		case 3:
			current.AltLabels.Reset()
			desired.AltLabels.SetTo(cm.LocalizedStringList{"en-US": {}})

			want["/altLabels"] = map[string][]string{"en-US": {}}
		}

		if rapid.Bool().Draw(t, "clear definition") {
			desired.Definition = nullLocalizedString()
			want["/definition"] = nil
		}

		switch rapid.IntRange(0, 3).Draw(t, "notations") {
		case 0: // Unchanged.
		case 1:
			desired.Notations = nil
		case 2:
			desired.Notations = []string{}
			want["/notations"] = []string{}
		case 3:
			current.Notations = []string{"CHAIR", "SEAT", "CHAIR"}
			desired.Notations = []string{"CHAIR", "CHAIR", "SEAT"}
			want["/notations"] = []string{"CHAIR", "CHAIR", "SEAT"}
		}

		if rapid.Bool().Draw(t, "replace relationship") {
			id := "new-" + rapid.StringN(0, 12, 48).Draw(t, "target")
			desired.Broader = []cm.TaxonomyConceptLink{cm.NewTaxonomyConceptLink(id)}
			want["/broader"] = []any{
				map[string]any{"sys": map[string]any{"type": "Link", "linkType": "TaxonomyConcept", "id": id}},
			}
		}

		beforeCurrent := cloneTaxonomyConceptRequest(t, current)
		beforeDesired := cloneTaxonomyConceptRequest(t, desired)
		patch, err := taxonomyPatch(current, desired)
		require.NoError(t, err)
		require.Equal(t, beforeCurrent, current)
		require.Equal(t, beforeDesired, desired)
		require.Len(t, patch, len(want))

		for index, path := range slices.Sorted(maps.Keys(want)) {
			require.Equal(t, cm.TaxonomyPatchItemOpAdd, patch[index].Op)
			require.Equal(t, path, patch[index].Path)
			require.JSONEq(t, testJSON(want[path]), string(patch[index].Value))
		}
	})
}
