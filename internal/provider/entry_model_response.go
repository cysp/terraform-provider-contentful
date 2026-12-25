package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewEntryResourceModelFromResponse(entry cm.Entry) EntryModel {
	spaceID := entry.Sys.Space.Sys.ID
	environmentID := entry.Sys.Environment.Sys.ID
	contentTypeID := entry.Sys.ContentType.Sys.ID
	entryID := entry.Sys.ID

	model := EntryModel{
		IDIdentityModel:    NewIDIdentityModelFromMultipartID(spaceID, environmentID, entryID),
		EntryIdentityModel: NewEntryIdentityModel(spaceID, environmentID, entryID),
		ContentTypeID:      types.StringValue(contentTypeID),
		PublishedVersion:   types.Int64Null(),
	}
	if publishedVersion, ok := entry.Sys.PublishedVersion.Get(); ok {
		model.PublishedVersion = types.Int64Value(int64(publishedVersion))
	}

	model.Fields = NewEntryFieldsFromResponse(entry.Fields)
	model.Metadata = NewEntryMetadataFromResponse(entry.Metadata)
	model.Timeouts = TimeoutsNull()

	return model
}

func NewEntryFieldsFromResponse(fields cm.OptEntryFields) TypedMap[jsontypes.Normalized] {
	if !fields.IsSet() {
		return NewTypedMapNull[jsontypes.Normalized]()
	}

	elements := map[string]jsontypes.Normalized{}
	for k, v := range fields.Value {
		elements[k] = NewNormalizedJSONValue(v)
	}

	return NewTypedMap(elements)
}

func entryDraftMutationRequired(ctx context.Context, plan, state EntryModel) (bool, diag.Diagnostics) {
	fieldsEquivalent, fieldsDiags := entryResponseFieldsConsistent(ctx, plan.Fields, state.Fields, entryResponseFieldsExact)

	return !fieldsEquivalent || !entryMetadataEquivalent(plan.Metadata, state.Metadata), fieldsDiags
}

func entryMetadataEquivalent(left, right TypedObject[EntryMetadataValue]) bool {
	if left.IsNull() || left.IsUnknown() || right.IsNull() || right.IsUnknown() {
		return (left.IsNull() && right.IsNull()) || (left.IsUnknown() && right.IsUnknown())
	}

	// CMA has been observed to reorder unchanged metadata links.
	return unorderedStringListsEquivalent(left.Value().Concepts, right.Value().Concepts) &&
		unorderedStringListsEquivalent(left.Value().Tags, right.Value().Tags)
}

func mergeEntryResponseFieldsWithOmissionFallback(response, fallback TypedMap[jsontypes.Normalized]) TypedMap[jsontypes.Normalized] {
	if response.IsUnknown() || fallback.IsNull() || fallback.IsUnknown() {
		return response
	}

	if response.IsNull() && len(fallback.Elements()) == 0 {
		return fallback
	}

	responseElements := make(map[string]jsontypes.Normalized, len(response.Elements())+len(fallback.Elements()))
	maps.Copy(responseElements, response.Elements())

	changed := false

	for fieldID, value := range fallback.Elements() {
		if _, exists := responseElements[fieldID]; exists ||
			(!value.IsNull() && !entryFieldIsRawJSONNull(value) && !entryFieldHasOnlyEmptyLocalizedArrays(value)) {
			continue
		}

		responseElements[fieldID] = value
		changed = true
	}

	if !changed {
		return response
	}

	return NewTypedMap(responseElements)
}

func entryFieldIsRawJSONNull(value jsontypes.Normalized) bool {
	if value.IsNull() || value.IsUnknown() {
		return false
	}

	var decoded any

	return json.Unmarshal([]byte(value.ValueString()), &decoded) == nil && decoded == nil
}

func entryFieldHasOnlyEmptyLocalizedArrays(value jsontypes.Normalized) bool {
	if value.IsNull() || value.IsUnknown() {
		return false
	}

	var localized map[string]json.RawMessage

	err := json.Unmarshal([]byte(value.ValueString()), &localized)
	if err != nil || len(localized) == 0 {
		return false
	}

	for _, localeValue := range localized {
		var decoded any

		err = json.Unmarshal(localeValue, &decoded)
		if err != nil {
			return false
		}

		items, ok := decoded.([]any)
		if !ok || len(items) != 0 {
			return false
		}
	}

	return true
}

type entryResponseFieldPolicy uint8

const (
	entryResponseFieldsExact entryResponseFieldPolicy = iota
	entryResponseFieldsCreationDefaults
)

func projectEntryMutationResponse(
	ctx context.Context,
	plan, response EntryModel,
	fieldPolicy entryResponseFieldPolicy,
) (EntryModel, diag.Diagnostics, bool) {
	var diags diag.Diagnostics

	response.Timeouts = plan.Timeouts
	response.Fields = mergeEntryResponseFieldsWithOmissionFallback(response.Fields, plan.Fields)

	if !response.ContentTypeID.Equal(plan.ContentTypeID) {
		diags.AddError("Unexpected entry content type", fmt.Sprintf("Contentful returned content type %q after Terraform sent %q.", response.ContentTypeID.ValueString(), plan.ContentTypeID.ValueString()))
	}

	fieldsEquivalent, fieldsDiags := entryResponseFieldsConsistent(ctx, plan.Fields, response.Fields, fieldPolicy)
	diags.Append(fieldsDiags...)

	if !fieldsEquivalent {
		diags.AddError("Unexpected entry fields", "Contentful returned entry fields that differ from the effective Terraform plan.")
	}

	if !entryMetadataEquivalent(response.Metadata, plan.Metadata) {
		diags.AddError("Unexpected entry metadata", "Contentful returned entry metadata that differs from the effective Terraform plan.")
	}

	spaceID := plan.SpaceID
	environmentID := plan.EnvironmentID
	entryID := plan.EntryID

	if entryID.IsNull() || entryID.IsUnknown() {
		entryID = response.EntryID
	}

	identityConfirmed := response.SpaceID.Equal(spaceID) && response.EnvironmentID.Equal(environmentID) && response.EntryID.Equal(entryID)
	if !identityConfirmed {
		diags.AddError("Unexpected entry identity", "Contentful returned an entry identity that differs from the mutation endpoint.")
	}

	if !diags.HasError() {
		response.Fields = plan.Fields
		response.Metadata = plan.Metadata
	}

	response.EntryIdentityModel = EntryIdentityModel{SpaceID: spaceID, EnvironmentID: environmentID, EntryID: entryID}
	response.IDIdentityModel = NewIDIdentityModelFromMultipartID(spaceID.ValueString(), environmentID.ValueString(), entryID.ValueString())

	return response, diags, identityConfirmed
}

func entryResponseFieldsConsistent(
	ctx context.Context,
	plan, response TypedMap[jsontypes.Normalized],
	policy entryResponseFieldPolicy,
) (bool, diag.Diagnostics) {
	if plan.IsNull() || plan.IsUnknown() || response.IsNull() || response.IsUnknown() {
		return plan.Equal(response), nil
	}

	planFields := entryFieldsRequestProjection(plan).Elements()
	responseFields := entryFieldsRequestProjection(response).Elements()

	if policy == entryResponseFieldsCreationDefaults {
		// Check for missing fields before comparing values, even if defaults mask the difference in size.
		for key := range planFields {
			if _, ok := responseFields[key]; !ok {
				return false, nil
			}
		}
	} else if len(planFields) != len(responseFields) {
		return false, nil
	}

	var diags diag.Diagnostics

	for key, planned := range planFields {
		returned, ok := responseFields[key]
		if !ok {
			return false, diags
		}

		if planned.IsUnknown() || returned.IsUnknown() {
			if !planned.Equal(returned) {
				return false, diags
			}

			continue
		}

		equivalent, elementDiags := planned.StringSemanticEquals(ctx, returned)
		diags.Append(elementDiags...)

		if diags.HasError() || !equivalent {
			return false, diags
		}
	}

	return true, diags
}

func NewEntryMetadataFromResponse(metadata cm.OptEntryMetadata) TypedObject[EntryMetadataValue] {
	if !metadata.IsSet() {
		return NewTypedObjectNull[EntryMetadataValue]()
	}

	conceptsValue := NewTypedListNull[types.String]()

	if metadata.Value.Concepts != nil {
		concepts := []types.String{}

		for _, concept := range metadata.Value.Concepts {
			concepts = append(concepts, types.StringValue(concept.Sys.ID))
		}

		conceptsValue = NewTypedList(concepts)
	}

	tagsValue := NewTypedListNull[types.String]()

	if metadata.Value.Tags != nil {
		tags := []types.String{}

		for _, tag := range metadata.Value.Tags {
			tags = append(tags, types.StringValue(tag.Sys.ID))
		}

		tagsValue = NewTypedList(tags)
	}

	return NewTypedObject(EntryMetadataValue{
		Concepts: conceptsValue,
		Tags:     tagsValue,
	})
}
