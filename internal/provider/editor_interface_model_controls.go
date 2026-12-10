//nolint:dupl
package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (v EditorInterfaceControlValue) ToEditorInterfaceControlsItem(valuePath path.Path) (cm.EditorInterfaceControlsItem, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	fieldID, fieldIDDiags := requestRequiredString(v.FieldID, valuePath.AtName("field_id"))
	diags.Append(fieldIDDiags...)

	widgetNamespace, widgetNamespaceDiags := requestOmittableString(v.WidgetNamespace, valuePath.AtName("widget_namespace"))
	diags.Append(widgetNamespaceDiags...)

	widgetID, widgetIDDiags := requestOmittableString(v.WidgetID, valuePath.AtName("widget_id"))
	diags.Append(widgetIDDiags...)

	settings, settingsDiags := editorInterfaceOptionalSettings(v.Settings, valuePath.AtName("settings"))
	diags.Append(settingsDiags...)

	if diags.HasError() {
		return cm.EditorInterfaceControlsItem{}, diags
	}

	return cm.EditorInterfaceControlsItem{
		FieldId:         fieldID,
		WidgetNamespace: widgetNamespace,
		WidgetId:        widgetID,
		Settings:        settings,
	}, diags
}

func NewEditorInterfaceControlListValueFromResponse(_ context.Context, path path.Path, controlsItems []cm.EditorInterfaceControlsItem) (TypedList[TypedObject[EditorInterfaceControlValue]], diag.Diagnostics) {
	diags := diag.Diagnostics{}

	listElementValues := make([]TypedObject[EditorInterfaceControlValue], len(controlsItems))

	for index, item := range controlsItems {
		path := path.AtListIndex(index)

		controlValue, controlValueDiags := NewEditorInterfaceControlValueFromResponse(path, item)
		diags.Append(controlValueDiags...)

		listElementValues[index] = controlValue
	}

	list := NewTypedList(listElementValues)

	return list, diags
}

func NewEditorInterfaceControlValueFromResponse(path path.Path, item cm.EditorInterfaceControlsItem) (TypedObject[EditorInterfaceControlValue], diag.Diagnostics) {
	settings, diags := editorInterfaceSettingsFromResponse(path.AtName("settings"), item.Settings)

	value := EditorInterfaceControlValue{
		FieldID:         types.StringValue(item.FieldId),
		WidgetNamespace: util.OptStringToStringValue(item.WidgetNamespace),
		WidgetID:        util.OptStringToStringValue(item.WidgetId),
		Settings:        settings,
	}

	return NewTypedObject(value), diags
}
