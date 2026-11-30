package testdata

import (
	"encoding/json"
	"fmt"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework/path"

	provider "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pgregory.net/rapid"
)

func ContentTypeModel(spaceID, environmentID, contentTypeID string) *rapid.Generator[provider.ContentTypeModel] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeModel {
		fieldIds := rapid.SliceOfNDistinct(AlphanumericStringOfN(1, 10), 0, 5, rapid.ID).Draw(t, "fieldIds")
		displayField := ""
		if len(fieldIds) > 0 {
			displayField = rapid.SampledFrom(fieldIds).Draw(t, "displayField")
		}

		return provider.ContentTypeModel{
			IDIdentityModel:          provider.NewIDIdentityModelFromMultipartID(spaceID, environmentID, contentTypeID),
			ContentTypeIdentityModel: provider.NewContentTypeIdentityModel(spaceID, environmentID, contentTypeID),
			Name:                     rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue).Draw(t, "name"),
			Description:              rapid.Map(rapid.StringN(1, 20, 20), types.StringValue).Draw(t, "description"),
			DisplayField:             types.StringValue(displayField),
			PublishedVersion:         types.Int64Null(),
			Fields:                   ContentTypeFields(fieldIds).Draw(t, "fields"),
			Metadata:                 rapid.Map(ContentTypeMetadataValue(), provider.NewTypedObject).Draw(t, "metadata"),
			Timeouts:                 provider.TimeoutsNull(),
		}
	})
}

func ContentTypeFields(fieldIds []string) *rapid.Generator[provider.TypedList[provider.TypedObject[provider.ContentTypeFieldValue]]] {
	return rapid.Custom(func(t *rapid.T) provider.TypedList[provider.TypedObject[provider.ContentTypeFieldValue]] {
		if len(fieldIds) == 0 {
			rapid.Bool().Draw(t, "empty")
			return provider.NewTypedList([]provider.TypedObject[provider.ContentTypeFieldValue]{})
		}

		values := make([]provider.TypedObject[provider.ContentTypeFieldValue], len(fieldIds))
		for i, fieldId := range fieldIds {
			values[i] = rapid.Map(ContentTypeFieldValue(fieldId), provider.NewTypedObject).Draw(t, fmt.Sprintf("fields[%s]", fieldId))
		}
		return provider.NewTypedList(values)
	})
}

// ContentTypeFieldValue generates representable converter inputs, including
// irregular optional-field combinations. It does not enforce CMA validation.
func ContentTypeFieldValue(fieldId string) *rapid.Generator[provider.ContentTypeFieldValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeFieldValue {
		fieldType := rapid.SampledFrom([]string{
			"Symbol", "Text", "Integer", "Number", "Boolean", "Date", "Location", "Object", "RichText", "Link", "Array", "ResourceLink",
		}).Draw(t, "type")
		linkType := types.StringNull()
		items := provider.NewTypedObjectNull[provider.ContentTypeFieldItemsValue]()
		allowedResources := provider.NewTypedListNull[provider.TypedObject[provider.ContentTypeFieldAllowedResourceItemValue]]()

		switch fieldType {
		case "Link":
			linkType = types.StringValue(rapid.SampledFrom([]string{"Entry", "Asset"}).Draw(t, "linkType"))
		case "Array":
			items = rapid.Map(ContentTypeFieldItemsValue(), provider.NewTypedObject).Draw(t, "items")
		case "ResourceLink":
			allowedResources = rapid.Map(rapid.SliceOfN(rapid.Map(ContentTypeFieldAllowedResourceItemValue(), provider.NewTypedObject), 0, 2), provider.NewTypedList).Draw(t, "allowedResources")
		}

		// Keep raw representable combinations alongside ordinary typed shapes:
		// conversion preserves optional members without imposing field rules.
		if rapid.Bool().Draw(t, "rawOptionalFields") {
			linkType = RandomZeroable(rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue)).Draw(t, "linkType")
			items = RandomZeroable(rapid.Map(ContentTypeFieldItemsValue(), provider.NewTypedObject)).Draw(t, "items")
			allowedResources = RandomZeroable(rapid.Map(rapid.SliceOfN(rapid.Map(ContentTypeFieldAllowedResourceItemValue(), provider.NewTypedObject), 0, 2), provider.NewTypedList)).Draw(t, "allowedResources")
		}

		validations, _ := ContentTypeValidationSamples(t, fieldType, linkType.ValueString())
		return provider.ContentTypeFieldValue{
			ID:               types.StringValue(fieldId),
			Name:             rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue).Draw(t, "name"),
			FieldType:        types.StringValue(fieldType),
			LinkType:         linkType,
			Disabled:         rapid.Map(rapid.Bool(), types.BoolValue).Draw(t, "disabled"),
			Omitted:          rapid.Map(rapid.Bool(), types.BoolValue).Draw(t, "omitted"),
			Required:         rapid.Map(rapid.Bool(), types.BoolValue).Draw(t, "required"),
			DefaultValue:     RandomZeroable(contentTypeJSONObject("en-US")).Draw(t, "defaultValue"),
			Items:            items,
			Localized:        rapid.Map(rapid.Bool(), types.BoolValue).Draw(t, "localized"),
			Validations:      validations,
			AllowedResources: allowedResources,
		}
	})
}

func ContentTypeFieldItemsValue() *rapid.Generator[provider.ContentTypeFieldItemsValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeFieldItemsValue {
		itemsType := rapid.SampledFrom([]string{"Symbol", "Link"}).Draw(t, "type")
		linkType := types.StringNull()
		if itemsType == "Link" {
			linkType = types.StringValue(rapid.SampledFrom([]string{"Entry", "Asset"}).Draw(t, "linkType"))
		}

		validations, _ := ContentTypeValidationSamples(t, itemsType, linkType.ValueString())
		return provider.ContentTypeFieldItemsValue{
			ItemsType:   types.StringValue(itemsType),
			LinkType:    linkType,
			Validations: validations,
		}
	})
}

// Generate supported draft rules independently of the validation schema.
// Rich Text child messages can carry arbitrary JSON through a round trip.
func ContentTypeValidationSamples(t *rapid.T, fieldType, linkType string) (provider.TypedList[provider.ContentTypeValidation], []jx.Raw) {
	rules := []jx.Raw{}
	for range rapid.IntRange(0, 2).Draw(t, "ruleCount") {
		var rule map[string]any
		switch fieldType {
		case "Symbol", "Text", "Integer", "Number":
			rule = map[string]any{"in": []any{rapid.Int64().Draw(t, "choice"), nil}}
		case "Object", "Array":
			rule = map[string]any{"size": map[string]any{"min": rapid.IntRange(0, 20).Draw(t, "min"), "max": 25}}
		case "Date":
			rule = map[string]any{"dateRange": map[string]any{"max": "2026-03-01", "before": nil}}
		case "Link":
			selector := "linkContentType"
			if linkType == "Asset" {
				selector = "linkMimetypeGroup"
			}
			rule = map[string]any{selector: AlphanumericStringOfN(1, 12).Draw(t, "linkChoice")}
		case "RichText":
			child := map[string]any{"linkContentType": "article", "message": jsonValue(2).Draw(t, "message")}
			rule = map[string]any{"nodes": map[string]any{"entry-hyperlink": []any{child}}}
		default:
			return provider.NewTypedList([]provider.ContentTypeValidation{}), rules
		}

		encoded, err := json.Marshal(rule)
		if err != nil {
			t.Fatalf("marshal validation: %v", err)
		}
		rules = append(rules, encoded)
	}
	native, diags := provider.NewValidationsListFromResponse(t.Context(), path.Root("rules"), rules)
	if diags.HasError() {
		t.Fatalf("invalid generated rule: %v", diags)
	}
	return native, rules
}

func ContentTypeFieldAllowedResourceItemValue() *rapid.Generator[provider.ContentTypeFieldAllowedResourceItemValue] {
	return rapid.OneOf(
		ContentTypeFieldAllowedResourceItemValueContentfulEntry(),
		ContentTypeFieldAllowedResourceItemValueExternal(),
	)
}

func ContentTypeFieldAllowedResourceItemValueContentfulEntry() *rapid.Generator[provider.ContentTypeFieldAllowedResourceItemValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeFieldAllowedResourceItemValue {
		return provider.ContentTypeFieldAllowedResourceItemValue{
			ContentfulEntry: rapid.Map(ContentTypeFieldAllowedResourceItemContentfulEntryValue(), provider.NewTypedObject).Draw(t, "contentfulEntry"),
		}
	})
}

func ContentTypeFieldAllowedResourceItemValueExternal() *rapid.Generator[provider.ContentTypeFieldAllowedResourceItemValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeFieldAllowedResourceItemValue {
		return provider.ContentTypeFieldAllowedResourceItemValue{
			External: rapid.Map(ContentTypeFieldAllowedResourceItemExternalValue(), provider.NewTypedObject).Draw(t, "external"),
		}
	})
}

func ContentTypeFieldAllowedResourceItemContentfulEntryValue() *rapid.Generator[provider.ContentTypeFieldAllowedResourceItemContentfulEntryValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeFieldAllowedResourceItemContentfulEntryValue {
		return provider.ContentTypeFieldAllowedResourceItemContentfulEntryValue{
			Source:       rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue).Draw(t, "source"),
			ContentTypes: rapid.Map(rapid.SliceOfN(AlphanumericStringOfN(1, 10), 0, 3), provider.NewTypedListFromStringSlice).Draw(t, "contentTypes"),
		}
	})
}

func ContentTypeFieldAllowedResourceItemExternalValue() *rapid.Generator[provider.ContentTypeFieldAllowedResourceItemExternalValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeFieldAllowedResourceItemExternalValue {
		return provider.ContentTypeFieldAllowedResourceItemExternalValue{
			TypeID: rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue).Draw(t, "typeID"),
		}
	})
}

func ContentTypeMetadataValue() *rapid.Generator[provider.ContentTypeMetadataValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeMetadataValue {
		return provider.ContentTypeMetadataValue{
			Annotations: RandomZeroable(NormalizedJSONStringValue()).Draw(t, "annotations"),
			Taxonomy:    RandomZeroable(ContentTypeMetadataTaxonomyList()).Draw(t, "taxonomy"),
		}
	})
}

func ContentTypeMetadataTaxonomyItemConceptValue() *rapid.Generator[provider.ContentTypeMetadataTaxonomyItemConceptValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeMetadataTaxonomyItemConceptValue {
		return provider.ContentTypeMetadataTaxonomyItemConceptValue{
			ID:       rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue).Draw(t, "id"),
			Required: rapid.Map(rapid.Bool(), types.BoolValue).Draw(t, "required"),
		}
	})
}

func ContentTypeMetadataTaxonomyItemConceptSchemeValue() *rapid.Generator[provider.ContentTypeMetadataTaxonomyItemConceptSchemeValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeMetadataTaxonomyItemConceptSchemeValue {
		return provider.ContentTypeMetadataTaxonomyItemConceptSchemeValue{
			ID:       rapid.Map(AlphanumericStringOfN(1, 10), types.StringValue).Draw(t, "id"),
			Required: rapid.Map(rapid.Bool(), types.BoolValue).Draw(t, "required"),
		}
	})
}

func ContentTypeMetadataTaxonomyList() *rapid.Generator[provider.TypedList[provider.TypedObject[provider.ContentTypeMetadataTaxonomyItemValue]]] {
	return rapid.Map(
		rapid.SliceOfN(
			rapid.Map(ContentTypeMetadataTaxonomyItemValue(), provider.NewTypedObject),
			0,
			3,
		),
		provider.NewTypedList,
	)
}

func ContentTypeMetadataTaxonomyItemValue() *rapid.Generator[provider.ContentTypeMetadataTaxonomyItemValue] {
	return rapid.OneOf(
		ContentTypeMetadataTaxonomyItemValueConcept(),
		ContentTypeMetadataTaxonomyItemValueConceptScheme(),
	)
}

func ContentTypeMetadataTaxonomyItemValueConcept() *rapid.Generator[provider.ContentTypeMetadataTaxonomyItemValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeMetadataTaxonomyItemValue {
		return provider.ContentTypeMetadataTaxonomyItemValue{
			TaxonomyConcept: rapid.Map(ContentTypeMetadataTaxonomyItemConceptValue(), provider.NewTypedObject).Draw(t, "taxonomyConcept"),
		}
	})
}

func ContentTypeMetadataTaxonomyItemValueConceptScheme() *rapid.Generator[provider.ContentTypeMetadataTaxonomyItemValue] {
	return rapid.Custom(func(t *rapid.T) provider.ContentTypeMetadataTaxonomyItemValue {
		return provider.ContentTypeMetadataTaxonomyItemValue{
			TaxonomyConceptScheme: rapid.Map(ContentTypeMetadataTaxonomyItemConceptSchemeValue(), provider.NewTypedObject).Draw(t, "taxonomyConceptScheme"),
		}
	})
}

// Generate object-shaped wire values independently of production validation.
func contentTypeJSONObject(key string) *rapid.Generator[jsontypes.Normalized] {
	return rapid.Map(jsonValue(2), func(value any) jsontypes.Normalized {
		encoded, _ := json.Marshal(map[string]any{key: value})
		return jsontypes.NewNormalizedValue(string(encoded))
	})
}
