package provider

import (
	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/go-faster/jx"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewFieldsListFromResponse(items []cm.ContentTypeField) TypedList[TypedObject[ContentTypeFieldValue]] {
	listElementValues := make([]TypedObject[ContentTypeFieldValue], len(items))

	for index, item := range items {
		listElementValues[index] = NewFieldsValueFromResponse(item)
	}

	return NewTypedList(listElementValues)
}

func NewFieldsValueFromResponse(item cm.ContentTypeField) TypedObject[ContentTypeFieldValue] {
	defaultValueValue := jsontypes.NewNormalizedNull()
	if item.DefaultValue != nil {
		defaultValueValue = NewNormalizedJSONValue(item.DefaultValue)
	}

	value := ContentTypeFieldValue{
		ID:               types.StringValue(item.ID),
		Name:             types.StringValue(item.Name),
		FieldType:        types.StringValue(item.Type),
		LinkType:         util.OptStringToStringValue(item.LinkType),
		DefaultValue:     defaultValueValue,
		Localized:        util.OptBoolToBoolValue(item.Localized),
		Disabled:         util.OptBoolToBoolValue(item.Disabled),
		Omitted:          util.OptBoolToBoolValue(item.Omitted),
		Required:         util.OptBoolToBoolValue(item.Required),
		Items:            NewItemsValueFromResponse(item.Items),
		Validations:      NewValidationsListFromResponse(item.Validations),
		AllowedResources: NewTypedListNull[TypedObject[ContentTypeFieldAllowedResourceItemValue]](),
	}

	if allowedResources, ok := item.GetAllowedResources().Get(); ok {
		value.AllowedResources = NewContentTypeFieldAllowedResourcesListFromResponse(allowedResources)
	}

	return NewTypedObject(value)
}

func NewItemsValueFromResponse(item cm.OptContentTypeFieldItems) TypedObject[ContentTypeFieldItemsValue] {
	itemItems, itemItemsOk := item.Get()
	if !itemItemsOk {
		return NewTypedObjectNull[ContentTypeFieldItemsValue]()
	}

	value := ContentTypeFieldItemsValue{
		ItemsType:   util.OptStringToStringValue(itemItems.Type),
		LinkType:    util.OptStringToStringValue(itemItems.LinkType),
		Validations: NewValidationsListFromResponse(itemItems.Validations),
	}

	return NewTypedObject(value)
}

func NewValidationsListFromResponse(validations []jx.Raw) TypedList[jsontypes.Normalized] {
	validationElements := make([]jsontypes.Normalized, len(validations))

	for i, validation := range validations {
		validationElements[i] = NewNormalizedJSONValue(validation)
	}

	return NewTypedList(validationElements)
}

func NewContentTypeFieldAllowedResourcesListFromResponse(allowedResources []cm.ContentTypeFieldAllowedResource) TypedList[TypedObject[ContentTypeFieldAllowedResourceItemValue]] {
	allowedResourceElements := make([]TypedObject[ContentTypeFieldAllowedResourceItemValue], len(allowedResources))

	for i, allowedResource := range allowedResources {
		switch allowedResource.Type {
		case contentfulEntryAllowedResourceType:
			allowedResourceElements[i] = NewTypedObject(ContentTypeFieldAllowedResourceItemValue{
				ContentfulEntry: NewTypedObject(ContentTypeFieldAllowedResourceItemContentfulEntryValue{
					Source:       types.StringPointerValue(allowedResource.Source.ValueStringPointer()),
					ContentTypes: NewTypedListFromStringSlice(allowedResource.ContentTypes),
				}),
				External: NewTypedObjectNull[ContentTypeFieldAllowedResourceItemExternalValue](),
			})

		default:
			allowedResourceElements[i] = NewTypedObject(ContentTypeFieldAllowedResourceItemValue{
				ContentfulEntry: NewTypedObjectNull[ContentTypeFieldAllowedResourceItemContentfulEntryValue](),
				External: NewTypedObject(ContentTypeFieldAllowedResourceItemExternalValue{
					TypeID: types.StringValue(allowedResource.Type),
				}),
			})
		}
	}

	return NewTypedList(allowedResourceElements)
}
