package provider

import (
	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func editorInterfaceLayoutFieldFromResponse(item cm.EditorInterfaceEditorLayoutFieldItem) TypedObject[EditorInterfaceLayoutFieldValue] {
	return NewTypedObject(EditorInterfaceLayoutFieldValue{FieldID: types.StringValue(item.FieldId)})
}

func (v EditorInterfaceLayoutFieldValue) ToEditorInterfaceEditorLayoutItem(valuePath path.Path) (cm.EditorInterfaceEditorLayoutItem, diag.Diagnostics) {
	fieldID, diags := requestRequiredString(v.FieldID, valuePath.AtName("field_id"))
	if diags.HasError() {
		return cm.EditorInterfaceEditorLayoutItem{}, diags
	}

	fieldItem := cm.EditorInterfaceEditorLayoutFieldItem{
		FieldId: fieldID,
	}

	return cm.NewEditorInterfaceEditorLayoutFieldItemEditorInterfaceEditorLayoutItem(fieldItem), diags
}
