package provider

import (
	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewExtensionModelFromResponse(response cm.Extension) (ExtensionModel, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	spaceID := response.Sys.Space.Sys.ID
	environmentID := response.Sys.Environment.Sys.ID
	extensionID := response.Sys.ID

	model := ExtensionModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID(spaceID, environmentID, extensionID),
		SpaceID:         types.StringValue(spaceID),
		EnvironmentID:   types.StringValue(environmentID),
		ExtensionID:     types.StringValue(extensionID),
	}

	extensionConfiguration := NewExtensionConfigurationFromResponse(response.Extension)
	model.Extension = &extensionConfiguration

	if response.Parameters != nil {
		parameters, err := parseNormalizedJSONValue(response.Parameters)
		if err != nil {
			diags.AddAttributeError(path.Root("parameters"), "Failed to read parameters", err.Error())
		}

		model.Parameters = parameters
	} else {
		model.Parameters = jsontypes.NewNormalizedNull()
	}

	return model, diags
}

func NewExtensionConfigurationFromResponse(response cm.ExtensionConfiguration) ExtensionConfiguration {
	model := ExtensionConfiguration{
		Name:    types.StringValue(response.Name),
		Src:     types.StringNull(),
		SrcDoc:  types.StringNull(),
		Sidebar: types.BoolPointerValue(response.Sidebar.ValueBoolPointer()),
	}

	if src, ok := response.Src.Get(); ok {
		model.Src = types.StringValue(src)
	}

	if srcdoc, ok := response.Srcdoc.Get(); ok {
		model.SrcDoc = types.StringValue(srcdoc)
	}

	model.FieldTypes = supportedFieldTypesFromResponse(response.FieldTypes)
	model.Parameters = appDefinitionParametersFromResponse(response.Parameters)

	return model
}
