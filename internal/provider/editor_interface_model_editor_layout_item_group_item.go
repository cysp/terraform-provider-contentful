package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func NewEditorInterfaceEditorLayoutItemGroupItemValueListFromResponse(ctx context.Context, path path.Path, items []cm.EditorInterfaceEditorLayoutItem) (TypedList[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]], diag.Diagnostics) {
	if items == nil {
		return NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue]](), nil
	}

	diags := diag.Diagnostics{}

	listElementValues := make([]TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue], len(items))

	for index, item := range items {
		path := path.AtListIndex(index)

		editorLayoutValue, editorLayoutValueDiags := NewEditorInterfaceEditorLayoutItemValueFromResponse(ctx, path, item)
		diags.Append(editorLayoutValueDiags...)

		listElementValues[index] = editorLayoutValue
	}

	list := NewTypedList(listElementValues)

	return list, diags
}

func NewEditorInterfaceEditorLayoutItemValueFromResponse(ctx context.Context, path path.Path, item cm.EditorInterfaceEditorLayoutItem) (TypedObject[EditorInterfaceEditorLayoutItemGroupItemValue], diag.Diagnostics) {
	diags := diag.Diagnostics{}

	switch item.Type {
	case cm.EditorInterfaceEditorLayoutGroupItemEditorInterfaceEditorLayoutItem:
		itemGroupItem := item.EditorInterfaceEditorLayoutGroupItem

		groupValue, groupValueDiags := NewEditorInterfaceEditorLayoutItemGroupItemGroupValueFromResponse(ctx, path.AtName("group"), itemGroupItem)
		diags.Append(groupValueDiags...)

		if diags.HasError() {
			return NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupItemValue](), diags
		}

		return NewTypedObject(EditorInterfaceEditorLayoutItemGroupItemValue{
			Field: NewTypedObjectNull[EditorInterfaceLayoutFieldValue](),
			Group: groupValue,
		}), diags

	case cm.EditorInterfaceEditorLayoutFieldItemEditorInterfaceEditorLayoutItem:
		itemFieldItem := item.EditorInterfaceEditorLayoutFieldItem

		return NewTypedObject(EditorInterfaceEditorLayoutItemGroupItemValue{
			Group: NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupItemGroupValue](),
			Field: editorInterfaceLayoutFieldFromResponse(itemFieldItem),
		}), diags

	default:
		diags.AddAttributeWarning(path, "Unsupported editor layout item", "Contentful returned an unknown editor layout item type. Terraform state retains a known empty union; a later request conversion will reject it until configured.")

		return NewTypedObject(EditorInterfaceEditorLayoutItemGroupItemValue{
			Field: NewTypedObjectNull[EditorInterfaceLayoutFieldValue](),
			Group: NewTypedObjectNull[EditorInterfaceEditorLayoutItemGroupItemGroupValue](),
		}), diags
	}
}

func (v EditorInterfaceEditorLayoutItemGroupItemValue) ToEditorInterfaceEditorLayoutItem(ctx context.Context, valuePath path.Path) (cm.EditorInterfaceEditorLayoutItem, diag.Diagnostics) {
	fieldPath := valuePath.AtName("field")
	groupPath := valuePath.AtName("group")

	return convertExactlyOneKnownAlternative(
		valuePath,
		knownUnionAlternative[cm.EditorInterfaceEditorLayoutItem]{
			Name:  "field",
			Path:  fieldPath,
			Value: v.Field,
			Convert: func() (cm.EditorInterfaceEditorLayoutItem, diag.Diagnostics) {
				field, _ := v.Field.GetValue()

				return field.ToEditorInterfaceEditorLayoutItem(fieldPath)
			},
		},
		knownUnionAlternative[cm.EditorInterfaceEditorLayoutItem]{
			Name:  "group",
			Path:  groupPath,
			Value: v.Group,
			Convert: func() (cm.EditorInterfaceEditorLayoutItem, diag.Diagnostics) {
				group, _ := v.Group.GetValue()
				groupItem, diags := group.ToEditorInterfaceEditorLayoutGroupItem(ctx, groupPath)

				if diags.HasError() {
					return cm.EditorInterfaceEditorLayoutItem{}, diags
				}

				return cm.NewEditorInterfaceEditorLayoutGroupItemEditorInterfaceEditorLayoutItem(groupItem), diags
			},
		},
	)
}
