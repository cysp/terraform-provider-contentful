package provider

import (
	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewAppDefinitionResourceModelFromResponse(response cm.AppDefinition) AppDefinitionResourceModel {
	return AppDefinitionResourceModel{AppDefinitionBaseModel: NewAppDefinitionBaseModelFromResponse(response)}
}

func NewAppDefinitionDataSourceModelFromResponse(response cm.AppDefinition) AppDefinitionDataSourceModel {
	return AppDefinitionDataSourceModel{AppDefinitionBaseModel: NewAppDefinitionBaseModelFromResponse(response)}
}

func NewAppDefinitionBaseModelFromResponse(response cm.AppDefinition) AppDefinitionBaseModel {
	organizationID := response.Sys.Organization.Sys.ID
	appDefinitionID := response.Sys.ID

	model := AppDefinitionBaseModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID(organizationID, appDefinitionID),
		OrganizationID:  types.StringValue(organizationID),
		AppDefinitionID: types.StringValue(appDefinitionID),
	}

	model.Name = types.StringValue(response.Name)

	model.Src = types.StringPointerValue(response.Src.ValueStringPointer())

	if bundle, ok := response.Bundle.Get(); ok {
		model.BundleID = types.StringValue(bundle.Sys.ID)
	}

	model.Locations = NewAppDefinitionLocationItemSliceFromAppDefinitionLocations(response.Locations)
	model.Parameters = appDefinitionParametersFromResponse(response.Parameters)

	return model
}

func NewAppDefinitionLocationItemSliceFromAppDefinitionLocations(locations []cm.AppDefinitionLocationsItem) []AppDefinitionLocationsItem {
	if locations == nil {
		return nil
	}

	items := make([]AppDefinitionLocationsItem, len(locations))

	for i, location := range locations {
		fieldTypes := NewAppDefinitionLocationFieldTypesItemSliceFromFieldTypes(location.FieldTypes)

		items[i] = AppDefinitionLocationsItem{
			Location:   types.StringValue(location.Location),
			FieldTypes: fieldTypes,
		}

		if navigationItem, ok := location.NavigationItem.Get(); ok {
			items[i].NavigationItem = &AppDefinitionLocationNavigationItem{
				Name: types.StringValue(navigationItem.Name),
				Path: types.StringValue(navigationItem.Path),
			}
		}
	}

	return items
}

func NewAppDefinitionLocationFieldTypesItemSliceFromFieldTypes(fieldTypes []cm.AppDefinitionLocationsItemFieldTypesItem) []AppDefinitionLocationFieldTypesItem {
	if fieldTypes == nil {
		return nil
	}

	fieldTypedItems := make([]AppDefinitionLocationFieldTypesItem, len(fieldTypes))

	for i, fieldType := range fieldTypes {
		item := AppDefinitionLocationFieldTypesItem{
			Type:     types.StringValue(fieldType.Type),
			LinkType: types.StringPointerValue(fieldType.LinkType.ValueStringPointer()),
		}

		if fieldTypesItems, ok := fieldType.Items.Get(); ok {
			items := NewAppDefinitionLocationFieldTypeItemsItemSliceFromItems(fieldTypesItems)
			item.Items = &items
		}

		fieldTypedItems[i] = item
	}

	return fieldTypedItems
}

func NewAppDefinitionLocationFieldTypeItemsItemSliceFromItems(items cm.AppDefinitionLocationsItemFieldTypesItemItems) AppDefinitionLocationFieldTypeItemsItem {
	item := AppDefinitionLocationFieldTypeItemsItem{
		Type:     types.StringValue(items.Type),
		LinkType: types.StringPointerValue(items.LinkType.ValueStringPointer()),
	}

	return item
}

func appDefinitionParametersFromResponse(value cm.OptAppDefinitionParameters) *AppDefinitionParameters {
	parameters, ok := value.Get()
	if !ok {
		return nil
	}

	return &AppDefinitionParameters{
		Installation: appDefinitionParameterListFromResponse(parameters.Installation),
		Instance:     appDefinitionParameterListFromResponse(parameters.Instance),
	}
}

func appDefinitionParameterListFromResponse(parameters []cm.AppDefinitionParameter) []AppDefinitionParameter {
	if parameters == nil {
		return nil
	}

	result := make([]AppDefinitionParameter, len(parameters))
	for i, parameter := range parameters {
		result[i] = NewAppDefinitionParameterFromResponse(parameter)
	}

	return result
}

func NewAppDefinitionParameterFromResponse(parameter cm.AppDefinitionParameter) AppDefinitionParameter {
	model := AppDefinitionParameter{
		Name:        parameter.Name,
		ID:          parameter.ID,
		Description: parameter.Description.ValueStringPointer(),
		Type:        parameter.Type,
		Required:    parameter.Required.ValueBoolPointer(),
	}

	if parameter.Options != nil {
		optionsElements := make([]jsontypes.Normalized, 0, len(parameter.Options))

		for _, option := range parameter.Options {
			if option != nil {
				optionsElements = append(optionsElements, NewNormalizedJSONValue(option))
			}
		}

		model.Options = NewTypedList(optionsElements)
	}

	if parameter.Default != nil {
		model.Default = NewNormalizedJSONValue(parameter.Default)
	}

	if labels, ok := parameter.Labels.Get(); ok {
		model.Labels = &AppDefinitionParameterLabels{
			Empty: labels.Empty.ValueStringPointer(),
			True:  labels.True.ValueStringPointer(),
			False: labels.False.ValueStringPointer(),
		}
	}

	return model
}
