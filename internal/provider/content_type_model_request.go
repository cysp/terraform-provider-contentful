package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

const contentfulEntryAllowedResourceType = "Contentful:Entry"

func (m *ContentTypeModel) validateRequestConfiguration(config ContentTypeModel) diag.Diagnostics {
	metadataPath := path.Root("metadata")
	if m.Metadata.IsUnknown() {
		return rejectUnknownPlanForConfiguredAttribute(m.Metadata, config.Metadata, metadataPath)
	}

	metadata, ok := m.Metadata.GetValue()
	if !ok || !metadata.Taxonomy.IsUnknown() {
		return nil
	}

	configuredMetadata, configuredOK := config.Metadata.GetValue()
	if !configuredOK {
		return nil
	}

	return rejectUnknownPlanForConfiguredAttribute(metadata.Taxonomy, configuredMetadata.Taxonomy, metadataPath.AtName("taxonomy"))
}

func (m *ContentTypeModel) ToContentTypeRequestData(ctx context.Context, config ContentTypeModel) (cm.ContentTypeRequestData, diag.Diagnostics) {
	diags := m.validateRequestConfiguration(config)

	name, nameDiags := requestRequiredString(m.Name, path.Root("name"))
	diags.Append(nameDiags...)

	description, descriptionDiags := requestNullableString(m.Description, path.Root("description"))
	diags.Append(descriptionDiags...)

	displayField, displayFieldDiags := requestRequiredString(m.DisplayField, path.Root("display_field"))
	diags.Append(displayFieldDiags...)

	fields, fieldsDiags := FieldsListToContentTypeRequestDataFields(ctx, path.Root("fields"), m.Fields)
	diags.Append(fieldsDiags...)

	metadata, metadataDiags := ToOptContentTypeMetadata(ctx, path.Root("metadata"), m.Metadata)
	diags.Append(metadataDiags...)

	if diags.HasError() {
		return cm.ContentTypeRequestData{}, diags
	}

	return cm.ContentTypeRequestData{
		Name:         name,
		Description:  description,
		DisplayField: displayField,
		Fields:       fields,
		Metadata:     metadata,
	}, diags
}

func FieldsListToContentTypeRequestDataFields(
	ctx context.Context,
	valuePath path.Path,
	fieldsList TypedList[TypedObject[ContentTypeFieldValue]],
) ([]cm.ContentTypeField, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	switch {
	case fieldsList.IsUnknown():
		diags.AddAttributeError(
			valuePath,
			"Unexpected unknown content type fields",
			"Content type fields must be known before they can be sent to Contentful.",
		)
	case fieldsList.IsNull():
		diags.AddAttributeError(
			valuePath,
			"Unexpected null content type fields",
			"Content type fields are required.",
		)
	}

	if diags.HasError() {
		return nil, diags
	}

	diags.Append(validateContentTypeFieldIDs(fieldsList, valuePath)...)

	if diags.HasError() {
		return nil, diags
	}

	return convertKnownObjectListElements(ctx, valuePath, fieldsList.Elements(), ToContentTypeField)
}

func ToContentTypeField(
	ctx context.Context,
	valuePath path.Path,
	v ContentTypeFieldValue,
) (cm.ContentTypeField, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	fieldID, idDiags := requestRequiredString(v.ID, valuePath.AtName("id"))
	diags.Append(idDiags...)

	name, nameDiags := requestRequiredString(v.Name, valuePath.AtName("name"))
	diags.Append(nameDiags...)

	fieldType, fieldTypeDiags := requestRequiredString(v.FieldType, valuePath.AtName("type"))
	diags.Append(fieldTypeDiags...)

	localized, localizedDiags := requestRequiredBool(v.Localized, valuePath.AtName("localized"))
	diags.Append(localizedDiags...)

	required, requiredDiags := requestRequiredBool(v.Required, valuePath.AtName("required"))
	diags.Append(requiredDiags...)

	linkType, linkTypeDiags := requestOmittableString(v.LinkType, valuePath.AtName("link_type"))
	diags.Append(linkTypeDiags...)

	disabled, disabledDiags := requestOmittableBool(v.Disabled, valuePath.AtName("disabled"))
	diags.Append(disabledDiags...)

	omitted, omittedDiags := requestOmittableBool(v.Omitted, valuePath.AtName("omitted"))
	diags.Append(omittedDiags...)

	items, itemsDiags := ItemsObjectToOptContentTypeFieldItems(valuePath.AtName("items"), v.Items)
	diags.Append(itemsDiags...)

	validations, validationsDiags := ValidationsListToContentTypeRequestDataFieldValidations(valuePath.AtName("validations"), v.Validations)
	diags.Append(validationsDiags...)

	defaultValue := jx.Raw(nil)

	if v.DefaultValue.IsUnknown() {
		diags.AddAttributeError(
			valuePath.AtName("default_value"),
			"Unexpected unknown default value",
			"The content type field default value must be known before it can be sent to Contentful.",
		)
	} else if !v.DefaultValue.IsNull() {
		diags.Append(contentTypeJSONObjectValidator().validate(v.DefaultValue.ValueString(), valuePath.AtName("default_value"))...)
		defaultValue = jx.Raw(v.DefaultValue.ValueString())
	}

	allowedResourceItems, allowedResourceDiags := contentTypeFieldAllowedResourcesToRequest(
		ctx,
		valuePath.AtName("allowed_resources"),
		v.AllowedResources,
	)
	diags.Append(allowedResourceDiags...)

	if diags.HasError() {
		return cm.ContentTypeField{}, diags
	}

	allowedResources := cm.OptNilContentTypeFieldAllowedResourceArray{}

	if allowedResourceItems != nil {
		allowedResources.SetTo(allowedResourceItems)
	}

	return cm.ContentTypeField{
		ID:               fieldID,
		Name:             name,
		Type:             fieldType,
		LinkType:         linkType,
		Items:            items,
		Localized:        cm.NewOptBool(localized),
		Omitted:          omitted,
		Required:         cm.NewOptBool(required),
		Disabled:         disabled,
		DefaultValue:     defaultValue,
		Validations:      validations,
		AllowedResources: allowedResources,
	}, diags
}

func ItemsObjectToOptContentTypeFieldItems(
	valuePath path.Path,
	itemsObject TypedObject[ContentTypeFieldItemsValue],
) (cm.OptContentTypeFieldItems, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if itemsObject.IsUnknown() {
		diags.AddAttributeError(
			valuePath,
			"Unexpected unknown content type field items",
			"Content type field items must be known before they can be sent to Contentful.",
		)

		return cm.OptContentTypeFieldItems{}, diags
	}

	itemsValue, ok := itemsObject.GetValue()
	if !ok {
		return cm.OptContentTypeFieldItems{}, diags
	}

	items, itemsDiags := itemsValue.ToContentTypeFieldItems(valuePath)
	diags.Append(itemsDiags...)

	if diags.HasError() {
		return cm.OptContentTypeFieldItems{}, diags
	}

	return cm.NewOptContentTypeFieldItems(items), diags
}

func (v ContentTypeFieldItemsValue) ToContentTypeFieldItems(
	valuePath path.Path,
) (cm.ContentTypeFieldItems, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	itemsType, itemsTypeDiags := requestRequiredString(v.ItemsType, valuePath.AtName("type"))
	diags.Append(itemsTypeDiags...)

	linkType, linkTypeDiags := requestOmittableString(v.LinkType, valuePath.AtName("link_type"))
	diags.Append(linkTypeDiags...)

	validations, validationsDiags := ValidationsListToContentTypeRequestDataFieldValidations(valuePath.AtName("validations"), v.Validations)
	diags.Append(validationsDiags...)

	if diags.HasError() {
		return cm.ContentTypeFieldItems{}, diags
	}

	return cm.ContentTypeFieldItems{
		Type:        cm.NewOptString(itemsType),
		LinkType:    linkType,
		Validations: validations,
	}, diags
}

func ValidationsListToContentTypeRequestDataFieldValidations(
	valuePath path.Path,
	validationsList TypedList[jsontypes.Normalized],
) ([]jx.Raw, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	if validationsList.IsUnknown() {
		diags.AddAttributeError(
			valuePath,
			"Unexpected unknown content type field validations",
			"Content type field validations must be known before they can be sent to Contentful.",
		)

		return nil, diags
	}

	if validationsList.IsNull() {
		return []jx.Raw{}, diags
	}

	validations := make([]jx.Raw, 0, len(validationsList.Elements()))
	for index, validation := range validationsList.Elements() {
		validationPath := valuePath.AtListIndex(index)

		switch {
		case validation.IsUnknown():
			diags.AddAttributeError(
				validationPath,
				"Unexpected unknown content type field validation",
				"The validation must be known before it can be sent to Contentful.",
			)
		case validation.IsNull():
			diags.AddAttributeError(
				validationPath,
				"Unexpected null content type field validation",
				"Null validations cannot be sent to Contentful.",
			)
		default:
			diags.Append(contentTypeJSONObjectValidator().validate(validation.ValueString(), validationPath)...)
			validations = append(validations, jx.Raw(validation.ValueString()))
		}
	}

	if diags.HasError() {
		return nil, diags
	}

	return validations, diags
}

func contentTypeFieldAllowedResourcesToRequest(
	ctx context.Context,
	valuePath path.Path,
	allowedResourcesList TypedList[TypedObject[ContentTypeFieldAllowedResourceItemValue]],
) ([]cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
	if allowedResourcesList.IsUnknown() {
		return nil, diag.Diagnostics{diag.NewAttributeErrorDiagnostic(
			valuePath,
			"Unexpected unknown allowed resources",
			"Allowed resources must be known before they can be sent to Contentful.",
		)}
	}

	if allowedResourcesList.IsNull() {
		return nil, nil
	}

	return convertKnownObjectListElements(
		ctx,
		valuePath,
		allowedResourcesList.Elements(),
		func(_ context.Context, resourcePath path.Path, value ContentTypeFieldAllowedResourceItemValue) (cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
			return value.ToContentTypeFieldAllowedResource(resourcePath)
		},
	)
}

func (v ContentTypeFieldAllowedResourceItemValue) ToContentTypeFieldAllowedResource(
	valuePath path.Path,
) (cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
	externalPath := valuePath.AtName("external")
	contentfulEntryPath := valuePath.AtName("contentful_entry")

	return convertExactlyOneKnownAlternative(
		valuePath,
		knownUnionAlternative[cm.ContentTypeFieldAllowedResource]{
			Name:  "external",
			Path:  externalPath,
			Value: v.External,
			Convert: func() (cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
				external, _ := v.External.GetValue()

				return external.ToContentTypeFieldAllowedResource(externalPath)
			},
		},
		knownUnionAlternative[cm.ContentTypeFieldAllowedResource]{
			Name:  "contentful_entry",
			Path:  contentfulEntryPath,
			Value: v.ContentfulEntry,
			Convert: func() (cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
				contentfulEntry, _ := v.ContentfulEntry.GetValue()

				return contentfulEntry.ToContentTypeFieldAllowedResource(contentfulEntryPath)
			},
		},
	)
}

func (v ContentTypeFieldAllowedResourceItemExternalValue) ToContentTypeFieldAllowedResource(
	valuePath path.Path,
) (cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
	typePath := valuePath.AtName("type")

	typeID, diags := requestRequiredString(v.TypeID, typePath)
	if typeID == contentfulEntryAllowedResourceType {
		diags.AddAttributeError(typePath, "Invalid external resource type", "For Contentful:Entry, configure contentful_entry with source and content_types instead of external.")
	}

	if diags.HasError() {
		return cm.ContentTypeFieldAllowedResource{}, diags
	}

	return cm.ContentTypeFieldAllowedResource{Type: typeID}, diags
}

func (v ContentTypeFieldAllowedResourceItemContentfulEntryValue) ToContentTypeFieldAllowedResource(
	valuePath path.Path,
) (cm.ContentTypeFieldAllowedResource, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	source, sourceDiags := requestRequiredString(v.Source, valuePath.AtName("source"))
	diags.Append(sourceDiags...)

	contentTypesPath := valuePath.AtName("content_types")
	contentTypes := []string(nil)

	switch {
	case v.ContentTypes.IsUnknown():
		diags.AddAttributeError(
			contentTypesPath,
			"Unexpected unknown content types",
			"Allowed content types must be known before they can be sent to Contentful.",
		)
	case v.ContentTypes.IsNull():
		diags.AddAttributeError(
			contentTypesPath,
			"Unexpected null content types",
			"Allowed content types are required.",
		)
	default:
		var contentTypeDiags diag.Diagnostics

		contentTypes, contentTypeDiags = knownStringListElements(contentTypesPath, v.ContentTypes.Elements())
		diags.Append(contentTypeDiags...)
	}

	if diags.HasError() {
		return cm.ContentTypeFieldAllowedResource{}, diags
	}

	return cm.ContentTypeFieldAllowedResource{
		Type:         contentfulEntryAllowedResourceType,
		Source:       cm.NewOptString(source),
		ContentTypes: contentTypes,
	}, diags
}
