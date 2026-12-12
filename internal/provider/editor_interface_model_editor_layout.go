package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func NewEditorInterfaceEditorLayoutListValueFromResponse(ctx context.Context, valuePath path.Path, layout cm.OptNilEditorInterfaceEditorLayoutItemArray) (TypedList[TypedObject[EditorInterfaceEditorLayoutItemValue]], diag.Diagnostics) {
	items, present := layout.Get()

	list, diags := editorInterfaceListFromResponse(valuePath, items, present,
		func(itemPath path.Path, item cm.EditorInterfaceEditorLayoutItem) (TypedObject[EditorInterfaceEditorLayoutItemValue], diag.Diagnostics) {
			group, diags := NewEditorInterfaceEditorLayoutItemGroupValueFromResponse(ctx, itemPath, item)

			return NewTypedObject(EditorInterfaceEditorLayoutItemValue{Group: group}), diags
		},
	)
	if diags.HasError() {
		return NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemValue]](), diags
	}

	return list, diags
}
