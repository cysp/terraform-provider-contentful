package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewContentTypeResourceModelFromResponse(ctx context.Context, contentType cm.ContentType) (ContentTypeModel, diag.Diagnostics) {
	return newContentTypeResourceModelFromResponseAt(ctx, path.Empty(), contentType)
}

func newContentTypeResourceModelFromResponseAt(ctx context.Context, root path.Path, contentType cm.ContentType) (ContentTypeModel, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	spaceID := contentType.Sys.Space.Sys.ID
	environmentID := contentType.Sys.Environment.Sys.ID
	contentTypeID := contentType.Sys.ID

	model := ContentTypeModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID(spaceID, environmentID, contentTypeID),
		SpaceID:         types.StringValue(spaceID),
		EnvironmentID:   types.StringValue(environmentID),
		ContentTypeID:   types.StringValue(contentTypeID),
	}

	model.Name = types.StringValue(contentType.Name)
	model.Description = types.StringValue(contentType.Description.Or(""))

	model.DisplayField = types.StringValue(contentType.DisplayField.Or(""))
	if publishedVersion, ok := contentType.Sys.PublishedVersion.Get(); ok {
		model.PublishedVersion = types.Int64Value(int64(publishedVersion))
	} else {
		model.PublishedVersion = types.Int64Null()
	}

	fieldsList, fieldsListDiags := NewFieldsListFromResponse(ctx, root.AtName("fields"), contentType.Fields)
	diags.Append(fieldsListDiags...)

	model.Fields = fieldsList

	metadata, metadataDiags := NewContentTypeMetadataFromResponse(root.AtName("metadata"), contentType.Metadata)
	diags.Append(metadataDiags...)

	model.Metadata = metadata
	model.Timeouts = TimeoutsNull()

	return model, diags
}

// ProjectContentTypeMutationResponse makes the CMA response the recovery state
// first. Exact plan values are restored only after every owned value has been
// proven equivalent; this prevents a successful but contradictory CMA response
// being hidden in Terraform state. A known effective Plan constrains taxonomy
// even when configuration omitted it and planning preserved the prior value.
func ProjectContentTypeMutationResponse(ctx context.Context, contentType cm.ContentType, plan ContentTypeModel) (ContentTypeModel, diag.Diagnostics, diag.Diagnostics, bool) {
	data, responseDiags := NewContentTypeResourceModelFromResponse(ctx, contentType)

	data.Timeouts = plan.Timeouts
	if responseDiags.HasError() {
		return data, responseDiags, nil, false
	}

	consistencyDiags := diag.Diagnostics{}
	mismatch := false

	for _, identity := range []struct {
		valuePath       path.Path
		planned, remote types.String
	}{
		{path.Root("space_id"), plan.SpaceID, data.SpaceID},
		{path.Root("environment_id"), plan.EnvironmentID, data.EnvironmentID},
		{path.Root("content_type_id"), plan.ContentTypeID, data.ContentTypeID},
	} {
		if !identity.planned.IsNull() && !identity.planned.IsUnknown() && !identity.planned.Equal(identity.remote) {
			consistencyDiags.AddAttributeError(identity.valuePath, "Unexpected Contentful content type response", "The response identity differed from the requested Contentful endpoint.")

			mismatch = true
		}
	}

	identityConfirmed := !mismatch
	// The endpoint, rather than an accidental response body identity, is the
	// identity Terraform mutated and must remain usable for recovery.
	data.SpaceID, data.EnvironmentID, data.ContentTypeID = plan.SpaceID, plan.EnvironmentID, plan.ContentTypeID
	data.IDIdentityModel = NewIDIdentityModelFromMultipartID(plan.SpaceID.ValueString(), plan.EnvironmentID.ValueString(), plan.ContentTypeID.ValueString())

	candidate := data

	compare := func(name string, valuePath path.Path, planned, remote types.String) bool {
		if contentTypeMutationValueEquivalent(name, valuePath, planned, remote, &consistencyDiags) {
			return true
		}

		mismatch = true

		return false
	}

	if compare("name", path.Root("name"), plan.Name, data.Name) {
		candidate.Name = plan.Name
	}

	if compare("description", path.Root("description"), plan.Description, data.Description) {
		candidate.Description = plan.Description
	}

	if compare("display_field", path.Root("display_field"), plan.DisplayField, data.DisplayField) {
		candidate.DisplayField = plan.DisplayField
	}

	fieldsPath := path.Root("fields")
	if plan.Fields.IsUnknown() {
		consistencyDiags.AddAttributeError(fieldsPath, "Unexpected unknown value", "Terraform-owned content type fields must be known before Contentful can be changed.")

		mismatch = true
	} else if differencePath, equivalent := contentTypeFieldsEquivalentAt(fieldsPath, plan.Fields, data.Fields); equivalent {
		candidate.Fields = plan.Fields
	} else {
		consistencyDiags.AddAttributeError(differencePath, "Unexpected Contentful content type response", "The fields response differed meaningfully from the Terraform plan.")

		mismatch = true
	}

	metadata, metadataMismatch := reconcileContentTypeMetadata(plan.Metadata, data.Metadata, &consistencyDiags)
	candidate.Metadata = metadata
	mismatch = mismatch || metadataMismatch

	if !mismatch {
		data = candidate
	}

	return data, responseDiags, consistencyDiags, identityConfirmed
}

// reconcileContentTypeMetadata returns a candidate; the caller adopts it only
// after all resource reconciliation checks succeed.
func reconcileContentTypeMetadata(plan, response TypedObject[ContentTypeMetadataValue], diags *diag.Diagnostics) (TypedObject[ContentTypeMetadataValue], bool) {
	planMetadata, planKnown := plan.GetValue()
	if !planKnown {
		return response, false
	}

	dataMetadata, dataKnown := response.GetValue()
	annotationsPath := path.Root("metadata").AtName("annotations")
	taxonomyPath := path.Root("metadata").AtName("taxonomy")

	if !dataKnown {
		annotationsEquivalent := planMetadata.Annotations.IsUnknown() || contentTypeNormalizedJSONEquivalent(planMetadata.Annotations, jsontypes.NewNormalizedNull())
		taxonomyEquivalent := planMetadata.Taxonomy.IsUnknown() || planMetadata.Taxonomy.IsNull()

		if !annotationsEquivalent {
			diags.AddAttributeError(annotationsPath, "Unexpected Contentful content type response", "The metadata annotations response was missing from Contentful.")
		}

		if !taxonomyEquivalent {
			diags.AddAttributeError(taxonomyPath, "Unexpected Contentful content type response", "The metadata taxonomy response was missing from Contentful.")
		}

		return response, !annotationsEquivalent || !taxonomyEquivalent
	}

	candidate := dataMetadata
	mismatch := false

	if !planMetadata.Annotations.IsUnknown() {
		if contentTypeNormalizedJSONEquivalent(planMetadata.Annotations, dataMetadata.Annotations) {
			candidate.Annotations = planMetadata.Annotations
		} else {
			diags.AddAttributeError(annotationsPath, "Unexpected Contentful content type response", "The metadata annotations response differed meaningfully from the Terraform plan.")

			mismatch = true
		}
	}

	if !planMetadata.Taxonomy.IsUnknown() {
		if planMetadata.Taxonomy.Equal(dataMetadata.Taxonomy) {
			candidate.Taxonomy = planMetadata.Taxonomy
		} else {
			diags.AddAttributeError(taxonomyPath, "Unexpected Contentful content type response", "The metadata taxonomy response differed meaningfully from the Terraform plan.")

			mismatch = true
		}
	}

	return NewTypedObject(candidate), mismatch
}

func contentTypeMutationValueEquivalent(name string, valuePath path.Path, planned, remote types.String, diags *diag.Diagnostics) bool {
	if planned.IsUnknown() {
		diags.AddAttributeError(valuePath, "Unexpected unknown value", "A Terraform-owned content type value must be known before Contentful can be changed.")

		return false
	}

	if planned.Equal(remote) {
		return true
	}

	diags.AddAttributeError(valuePath, "Unexpected Contentful content type response", "The "+name+" response differed meaningfully from the Terraform plan.")

	return false
}

func contentTypeNormalizedJSONEquivalent(planned, remote jsontypes.Normalized) bool {
	if planned.IsNull() || planned.IsUnknown() || remote.IsNull() || remote.IsUnknown() {
		return planned.Equal(remote)
	}

	return NormalizeJSON([]byte(planned.ValueString())) == NormalizeJSON([]byte(remote.ValueString()))
}

// Contentful did not canonicalize any modeled scalar, field structure, field
// ordering, validation ordering, default, annotation, or taxonomy value in the
// documented CMA contract or focused live probes. Structural values therefore
// remain exact. Only JSON object representation is normalized, matching the
// provider's existing JSON request/response semantics; JSON array order remains
// significant.
func contentTypeValidationListEquivalentAt(valuePath path.Path, planned, remote TypedList[ContentTypeValidation]) (path.Path, bool) {
	if planned.IsNull() || planned.IsUnknown() || remote.IsNull() || remote.IsUnknown() {
		return valuePath, planned.Equal(remote)
	}

	limit := min(len(planned.Elements()), len(remote.Elements()))
	for index := range limit {
		if !validationValuesEquivalent(planned.Elements()[index].ObjectValue, remote.Elements()[index].ObjectValue) {
			return valuePath.AtListIndex(index), false
		}
	}

	if len(planned.Elements()) != len(remote.Elements()) {
		return valuePath.AtListIndex(limit), false
	}

	return valuePath, true
}

// Match the JSON-valued leaves using the same number-preserving normalization
// as other Content Type JSON, and preserve list order everywhere.
func validationValuesEquivalent(left, right attr.Value) bool {
	if left.Equal(right) {
		return true
	}

	if left.IsNull() || right.IsNull() || left.IsUnknown() || right.IsUnknown() {
		return false
	}

	switch value := left.(type) {
	case jsontypes.Normalized:
		other, ok := right.(jsontypes.Normalized)

		return ok && contentTypeNormalizedJSONEquivalent(value, other)
	case types.Object:
		other, ok := right.(types.Object)
		if !ok {
			return false
		}

		attrs := other.Attributes()
		for key, child := range value.Attributes() {
			if !validationValuesEquivalent(child, attrs[key]) {
				return false
			}
		}
	case types.List:
		other, ok := right.(types.List)
		if !ok || len(value.Elements()) != len(other.Elements()) {
			return false
		}

		for index, child := range value.Elements() {
			if !validationValuesEquivalent(child, other.Elements()[index]) {
				return false
			}
		}
	default:
		return false
	}

	return true
}

func contentTypeFieldItemsEquivalentAt(valuePath path.Path, planned, remote TypedObject[ContentTypeFieldItemsValue]) (path.Path, bool) {
	if planned.IsNull() || planned.IsUnknown() || remote.IsNull() || remote.IsUnknown() {
		return valuePath, planned.Equal(remote)
	}

	plannedValue, remoteValue := planned.Value(), remote.Value()
	for _, field := range []struct {
		name            string
		planned, remote attr.Value
	}{
		{"type", plannedValue.ItemsType, remoteValue.ItemsType},
		{"link_type", plannedValue.LinkType, remoteValue.LinkType},
	} {
		if !field.planned.Equal(field.remote) {
			return valuePath.AtName(field.name), false
		}
	}

	return contentTypeValidationListEquivalentAt(valuePath.AtName("validations"), plannedValue.Validations, remoteValue.Validations)
}

func contentTypeFieldsEquivalentAt(valuePath path.Path, planned, remote TypedList[TypedObject[ContentTypeFieldValue]]) (path.Path, bool) {
	if planned.IsNull() || planned.IsUnknown() || remote.IsNull() || remote.IsUnknown() {
		return valuePath, planned.Equal(remote)
	}

	limit := min(len(planned.Elements()), len(remote.Elements()))
	for index := range limit {
		plannedField, remoteField := planned.Elements()[index], remote.Elements()[index]
		fieldPath := valuePath.AtListIndex(index)

		if plannedField.IsNull() || plannedField.IsUnknown() || remoteField.IsNull() || remoteField.IsUnknown() {
			if !plannedField.Equal(remoteField) {
				return fieldPath, false
			}

			continue
		}

		plannedValue, remoteValue := plannedField.Value(), remoteField.Value()
		for _, field := range []struct {
			name            string
			planned, remote attr.Value
		}{
			{"id", plannedValue.ID, remoteValue.ID},
			{"name", plannedValue.Name, remoteValue.Name},
			{"type", plannedValue.FieldType, remoteValue.FieldType},
			{"link_type", plannedValue.LinkType, remoteValue.LinkType},
			{"disabled", plannedValue.Disabled, remoteValue.Disabled},
			{"omitted", plannedValue.Omitted, remoteValue.Omitted},
			{"required", plannedValue.Required, remoteValue.Required},
			{"localized", plannedValue.Localized, remoteValue.Localized},
			{"allowed_resources", plannedValue.AllowedResources, remoteValue.AllowedResources},
		} {
			if !field.planned.Equal(field.remote) {
				return fieldPath.AtName(field.name), false
			}
		}

		if !contentTypeNormalizedJSONEquivalent(plannedValue.DefaultValue, remoteValue.DefaultValue) {
			return fieldPath.AtName("default_value"), false
		}

		if differencePath, equivalent := contentTypeFieldItemsEquivalentAt(fieldPath.AtName("items"), plannedValue.Items, remoteValue.Items); !equivalent {
			return differencePath, false
		}

		if differencePath, equivalent := contentTypeValidationListEquivalentAt(fieldPath.AtName("validations"), plannedValue.Validations, remoteValue.Validations); !equivalent {
			return differencePath, false
		}
	}

	if len(planned.Elements()) != len(remote.Elements()) {
		return valuePath.AtListIndex(limit), false
	}

	return valuePath, true
}
