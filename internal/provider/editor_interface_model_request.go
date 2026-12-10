package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

func (model *EditorInterfaceModel) ToEditorInterfaceData(ctx context.Context) (cm.EditorInterfaceData, diag.Diagnostics) {
	diags := validateEditorInterfaceLayout(*model)

	request := cm.EditorInterfaceData{}

	editorLayout, editorLayoutSet, editorLayoutDiags := editorInterfaceOptionalObjectList(
		ctx,
		path.Root("editor_layout"),
		model.EditorLayout,
		func(ctx context.Context, valuePath path.Path, value EditorInterfaceEditorLayoutItemValue) (cm.EditorInterfaceEditorLayoutItem, diag.Diagnostics) {
			return value.ToEditorInterfaceEditorLayoutItem(ctx, valuePath)
		},
	)
	diags.Append(editorLayoutDiags...)

	if editorLayoutSet {
		request.EditorLayout.SetTo(editorLayout)
	}

	controls, controlsSet, controlsDiags := editorInterfaceOptionalObjectList(
		ctx,
		path.Root("controls"),
		model.Controls,
		func(_ context.Context, valuePath path.Path, value EditorInterfaceControlValue) (cm.EditorInterfaceControlsItem, diag.Diagnostics) {
			return value.ToEditorInterfaceControlsItem(valuePath)
		},
	)
	diags.Append(controlsDiags...)

	if controlsSet {
		request.Controls.SetTo(controls)
	}

	groupControls, groupControlsSet, groupControlsDiags := editorInterfaceOptionalObjectList(
		ctx,
		path.Root("group_controls"),
		model.GroupControls,
		func(_ context.Context, valuePath path.Path, value EditorInterfaceGroupControlValue) (cm.EditorInterfaceGroupControlsItem, diag.Diagnostics) {
			return value.ToEditorInterfaceGroupControlsItem(valuePath)
		},
	)
	diags.Append(groupControlsDiags...)

	if groupControlsSet {
		request.GroupControls.SetTo(groupControls)
	}

	editorsDiags := validateEditorInterfaceEditors(model.Editors)
	if !editorsDiags.HasError() {
		request.Editors, _, editorsDiags = editorInterfaceOptionalObjectList(ctx, path.Root("editors"), model.Editors, ToEditorInterfaceWidget)
	}

	diags.Append(editorsDiags...)

	sidebar, sidebarSet, sidebarDiags := editorInterfaceOptionalObjectList(ctx, path.Root("sidebar"), model.Sidebar, ToEditorInterfaceWidget)
	diags.Append(sidebarDiags...)

	if sidebarSet {
		request.Sidebar.SetTo(sidebar)
	}

	if diags.HasError() {
		return cm.EditorInterfaceData{}, diags
	}

	return request, diags
}
