package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/cysp/terraform-provider-contentful/internal/provider/util"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func ToEditorInterfaceWidget(_ context.Context, valuePath path.Path, v EditorInterfaceWidgetValue) (cm.EditorInterfaceWidget, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	widgetNamespace, widgetNamespaceDiags := requestRequiredString(v.WidgetNamespace, valuePath.AtName("widget_namespace"))
	diags.Append(widgetNamespaceDiags...)

	widgetID, widgetIDDiags := requestRequiredString(v.WidgetID, valuePath.AtName("widget_id"))
	diags.Append(widgetIDDiags...)

	disabled, disabledDiags := requestOmittableBool(v.Disabled, valuePath.AtName("disabled"))
	diags.Append(disabledDiags...)

	settings, settingsDiags := editorInterfaceOptionalSettings(v.Settings, valuePath.AtName("settings"))
	diags.Append(settingsDiags...)

	if diags.HasError() {
		return cm.EditorInterfaceWidget{}, diags
	}

	return cm.EditorInterfaceWidget{
		WidgetNamespace: widgetNamespace,
		WidgetId:        widgetID,
		Disabled:        disabled,
		Settings:        settings,
	}, diags
}

func NewEditorInterfaceWidgetFromResponse(path path.Path, item cm.EditorInterfaceWidget) (TypedObject[EditorInterfaceWidgetValue], diag.Diagnostics) {
	settings, diags := editorInterfaceSettingsFromResponse(path.AtName("settings"), item.Settings)

	value := EditorInterfaceWidgetValue{
		WidgetNamespace: types.StringValue(item.WidgetNamespace),
		WidgetID:        types.StringValue(item.WidgetId),
		Disabled:        util.OptBoolToBoolValue(item.Disabled),
		Settings:        settings,
	}

	return NewTypedObject(value), diags
}

func editorInterfaceEditorsFromResponse(response cm.EditorInterface) []cm.EditorInterfaceWidget {
	if response.Editors != nil {
		return response.Editors
	}

	editor, ok := response.Editor.Get()
	if !ok {
		return nil
	}

	// Treat a singular override as a replacement. The web app can restore
	// the default editor when the plural list omits it.
	disabledDefault := cm.EditorInterfaceWidget{
		WidgetNamespace: "editor-builtin", WidgetId: "default-editor", Disabled: cm.NewOptBool(true),
	}
	if editor.WidgetNamespace == disabledDefault.WidgetNamespace && editor.WidgetId == disabledDefault.WidgetId {
		return []cm.EditorInterfaceWidget{editor}
	}

	return []cm.EditorInterfaceWidget{editor, disabledDefault}
}

func editorInterfaceWidgetsFromResponse(path path.Path, widgets []cm.EditorInterfaceWidget) (TypedList[TypedObject[EditorInterfaceWidgetValue]], diag.Diagnostics) {
	diags := diag.Diagnostics{}

	listElementValues := make([]TypedObject[EditorInterfaceWidgetValue], len(widgets))

	for index, item := range widgets {
		widgetValue, widgetValueDiags := NewEditorInterfaceWidgetFromResponse(path.AtListIndex(index), item)
		diags.Append(widgetValueDiags...)

		listElementValues[index] = widgetValue
	}

	list := NewTypedList(listElementValues)

	return list, diags
}

func editorInterfaceSettingsFromResponse(valuePath path.Path, raw []byte) (jsontypes.Normalized, diag.Diagnostics) {
	if raw == nil {
		return jsontypes.NewNormalizedNull(), nil
	}

	settings, err := parseNormalizedJSONValue(raw)
	if err != nil {
		return settings, diag.Diagnostics{diag.NewAttributeErrorDiagnostic(valuePath, "Failed to read settings", err.Error())}
	}

	return settings, nil
}
