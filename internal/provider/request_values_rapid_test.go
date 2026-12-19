package provider_test

import (
	"fmt"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"
)

// A literal catalog defines wire values and relative diagnostic paths without
// using the converters. Lists combine successful unions, unresolved containers,
// invalid cardinalities, and invalid leaves at independently chosen positions.
func TestContentTypeTaxonomyRequestStateCombinations(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	nullConcept := NewTypedObjectNull[ContentTypeMetadataTaxonomyItemConceptValue]()
	nullScheme := NewTypedObjectNull[ContentTypeMetadataTaxonomyItemConceptSchemeValue]()
	concept := NewTypedObject(ContentTypeMetadataTaxonomyItemConceptValue{ID: types.StringValue(""), Required: types.BoolValue(false)})
	scheme := NewTypedObject(ContentTypeMetadataTaxonomyItemConceptSchemeValue{ID: types.StringValue("scheme"), Required: types.BoolNull()})

	type requestCase struct {
		item  TypedObject[ContentTypeMetadataTaxonomyItemValue]
		wire  cm.ContentTypeMetadataTaxonomyItem
		paths []string
	}

	invalid := []requestCase{
		{item: NewTypedObjectNull[ContentTypeMetadataTaxonomyItemValue](), paths: []string{""}},
		{item: NewTypedObjectUnknown[ContentTypeMetadataTaxonomyItemValue](), paths: []string{""}},
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{TaxonomyConcept: nullConcept, TaxonomyConceptScheme: nullScheme}), paths: []string{""}},
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{TaxonomyConcept: concept, TaxonomyConceptScheme: scheme}), paths: []string{""}},
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{TaxonomyConcept: concept, TaxonomyConceptScheme: NewTypedObjectUnknown[ContentTypeMetadataTaxonomyItemConceptSchemeValue]()}), paths: []string{".taxonomy_concept_scheme"}},
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{
			TaxonomyConcept: NewTypedObject(ContentTypeMetadataTaxonomyItemConceptValue{ID: types.StringUnknown(), Required: types.BoolUnknown()}), TaxonomyConceptScheme: nullScheme,
		}), paths: []string{".taxonomy_concept.id", ".taxonomy_concept.required"}},
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{
			TaxonomyConcept: nullConcept, TaxonomyConceptScheme: NewTypedObject(ContentTypeMetadataTaxonomyItemConceptSchemeValue{ID: types.StringNull(), Required: types.BoolUnknown()}),
		}), paths: []string{".taxonomy_concept_scheme.id", ".taxonomy_concept_scheme.required"}},
	}
	valid := []requestCase{
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{TaxonomyConcept: concept, TaxonomyConceptScheme: nullScheme}), wire: cm.ContentTypeMetadataTaxonomyItem{
			Sys: cm.ContentTypeMetadataTaxonomyItemSys{Type: "Link", LinkType: "TaxonomyConcept", ID: ""}, Required: cm.OptBool{Set: true, Value: false},
		}},
		{item: NewTypedObject(ContentTypeMetadataTaxonomyItemValue{TaxonomyConcept: nullConcept, TaxonomyConceptScheme: scheme}), wire: cm.ContentTypeMetadataTaxonomyItem{
			Sys: cm.ContentTypeMetadataTaxonomyItemSys{Type: "Link", LinkType: "TaxonomyConceptScheme", ID: "scheme"},
		}},
	}

	rapid.Check(t, func(t *rapid.T) {
		// Draw valid lists directly. Mixing every case uniformly makes successful
		// multi-item requests exponentially rare as the list grows.
		cases := valid
		if rapid.Bool().Draw(t, "include invalid items") {
			cases = append(cases, invalid...)
		}

		choices := rapid.SliceOfN(rapid.SampledFrom(cases), 0, 8).Draw(t, "items")
		items := make([]TypedObject[ContentTypeMetadataTaxonomyItemValue], len(choices))
		want := make([]cm.ContentTypeMetadataTaxonomyItem, len(choices))
		wantPaths := []string{}
		parent := rapid.IntRange(0, 9).Draw(t, "parent index")
		valuePath := path.Root("content_types").AtListIndex(parent).AtName("metadata").AtName("taxonomy")

		for index, test := range choices {
			items[index], want[index] = test.item, test.wire

			for _, suffix := range test.paths {
				wantPaths = append(wantPaths, fmt.Sprintf("content_types[%d].metadata.taxonomy[%d]%s", parent, index, suffix))
			}
		}

		actual, diags := ContentTypeMetadataTaxonomyItemsToContentTypeMetadataTaxonomySlice(ctx, valuePath, NewTypedList(items))
		require.Equal(t, wantPaths, attributeDiagnosticPaths(t, diags))
		require.Empty(t, diags.Warnings())

		if len(wantPaths) != 0 {
			require.Nil(t, actual, "valid siblings must not escape a failed request")

			return
		}

		require.Equal(t, want, actual, "preserve order, duplicates, empty IDs, false, and omitted optional booleans")
	})
}
