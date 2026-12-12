package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func NewEditorInterfaceEditorLayoutItemGroupItemGroupItemValueListFromResponse(ctx context.Context, valuePath path.Path, items []cm.EditorInterfaceEditorLayoutItem) (TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue]], diag.Diagnostics) {
	return editorInterfaceListFromResponse(valuePath, items, items != nil,
		func(itemPath path.Path, item cm.EditorInterfaceEditorLayoutItem) (TypedObject[EditorInterfaceEditorLayoutItemGroupItemGroupItemValue], diag.Diagnostics) {
			field, diags := NewEditorInterfaceEditorLayoutItemGroupItemGroupItemFieldValueFromResponse(ctx, itemPath, item)

			return NewTypedObject(EditorInterfaceEditorLayoutItemGroupItemGroupItemValue{Field: field}), diags
		},
	)
}

func NewEditorInterfaceEditorLayoutItemGroupItemGroupItemFieldValueFromResponse(_ context.Context, path path.Path, item cm.EditorInterfaceEditorLayoutItem) (TypedObject[EditorInterfaceLayoutFieldValue], diag.Diagnostics) {
	diags := diag.Diagnostics{}

	switch item.Type {
	case cm.EditorInterfaceEditorLayoutGroupItemEditorInterfaceEditorLayoutItem:
		diags.AddAttributeWarning(path, "Unsupported editor layout item", "Contentful returned a group where this layout position requires a field. Terraform state retains a known null value; a later request conversion will reject it until configured.")

		return NewTypedObjectNull[EditorInterfaceLayoutFieldValue](), diags

	case cm.EditorInterfaceEditorLayoutFieldItemEditorInterfaceEditorLayoutItem:
		return editorInterfaceLayoutFieldFromResponse(item.EditorInterfaceEditorLayoutFieldItem), diags
	default:
		diags.AddAttributeWarning(path, "Unsupported editor layout item", "Contentful returned an unknown editor layout item type. Terraform state retains a known null value; a later request conversion will reject it until configured.")

		return NewTypedObjectNull[EditorInterfaceLayoutFieldValue](), diags
	}
}

func (v EditorInterfaceEditorLayoutItemGroupItemGroupItemValue) ToEditorInterfaceEditorLayoutItem(path path.Path) (cm.EditorInterfaceEditorLayoutItem, diag.Diagnostics) {
	fieldPath := path.AtName("field")
	field, diags := editorInterfaceRequiredObject(v.Field, fieldPath)

	if diags.HasError() {
		return cm.EditorInterfaceEditorLayoutItem{}, diags
	}

	return field.ToEditorInterfaceEditorLayoutItem(fieldPath)
}
