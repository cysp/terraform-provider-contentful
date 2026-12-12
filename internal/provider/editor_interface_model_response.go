package provider

import (
	"context"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewEditorInterfaceResourceModelFromResponse(ctx context.Context, editorInterface cm.EditorInterface) (EditorInterfaceModel, diag.Diagnostics) {
	model, diags, _ := newEditorInterfaceResourceModelFromResponse(ctx, editorInterface)

	return model, diags
}

func newEditorInterfaceResourceModelFromResponse(ctx context.Context, editorInterface cm.EditorInterface) (EditorInterfaceModel, diag.Diagnostics, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	var editorLayoutDiags diag.Diagnostics

	spaceID := editorInterface.Sys.Space.Sys.ID
	environmentID := editorInterface.Sys.Environment.Sys.ID
	contentTypeID := editorInterface.Sys.ContentType.Sys.ID

	model := EditorInterfaceModel{
		IDIdentityModel: NewIDIdentityModelFromMultipartID(spaceID, environmentID, contentTypeID),
		SpaceID:         types.StringValue(spaceID),
		EnvironmentID:   types.StringValue(environmentID),
		ContentTypeID:   types.StringValue(contentTypeID),
	}

	model.EditorLayout, editorLayoutDiags = NewEditorInterfaceEditorLayoutListValueFromResponse(ctx, path.Root("editor_layout"), editorInterface.EditorLayout)
	diags.Append(editorLayoutDiags...)

	var listDiags diag.Diagnostics

	controls, hasControls := editorInterface.Controls.Get()
	model.Controls, listDiags = editorInterfaceListFromResponse(path.Root("controls"), controls, hasControls, NewEditorInterfaceControlValueFromResponse)
	diags.Append(listDiags...)

	groupControls, hasGroupControls := editorInterface.GroupControls.Get()
	model.GroupControls, listDiags = editorInterfaceListFromResponse(path.Root("group_controls"), groupControls, hasGroupControls, NewEditorInterfaceGroupControlValueFromResponse)
	diags.Append(listDiags...)

	tabs := editorInterfaceEditorsFromResponse(editorInterface)
	model.Editors, listDiags = editorInterfaceListFromResponse(path.Root("editors"), tabs, tabs != nil, NewEditorInterfaceWidgetFromResponse)
	diags.Append(listDiags...)

	sidebar, hasSidebar := editorInterface.Sidebar.Get()
	model.Sidebar, listDiags = editorInterfaceListFromResponse(path.Root("sidebar"), sidebar, hasSidebar, NewEditorInterfaceWidgetFromResponse)
	diags.Append(listDiags...)

	return model, diags, editorLayoutDiags
}

// Optional CMA arrays carry presence separately from their backing slice.
// A present nil slice is a known empty list. Raw slices use nil for absence.
func editorInterfaceListFromResponse[Item, Value any](
	valuePath path.Path, items []Item, present bool,
	project func(path.Path, Item) (TypedObject[Value], diag.Diagnostics),
) (TypedList[TypedObject[Value]], diag.Diagnostics) {
	if !present {
		return NewTypedListNull[TypedObject[Value]](), nil
	}

	var diags diag.Diagnostics

	values := make([]TypedObject[Value], len(items))

	for i, item := range items {
		value, itemDiags := project(valuePath.AtListIndex(i), item)
		diags.Append(itemDiags...)

		values[i] = value
	}

	return NewTypedList(values), diags
}

// ReconcileEditorInterfaceMutationResponse projects the complete mutation
// response and restores known effective Plan values only after proving that
// every API-backed value is losslessly, semantically equivalent. Endpoint
// identity always remains the requested Terraform target.
func ReconcileEditorInterfaceMutationResponse(ctx context.Context, editorInterface cm.EditorInterface, plan EditorInterfaceModel) (EditorInterfaceModel, diag.Diagnostics, diag.Diagnostics, bool) {
	state, responseDiags, editorLayoutDiags := newEditorInterfaceResourceModelFromResponse(ctx, editorInterface)
	reconciler := mutationResponseReconciler{resourceName: "Editor Interface"}
	reconciler.pinIdentity(path.Root("space_id"), plan.SpaceID, state.SpaceID, &state.SpaceID)
	reconciler.pinIdentity(path.Root("environment_id"), plan.EnvironmentID, state.EnvironmentID, &state.EnvironmentID)
	reconciler.pinIdentity(path.Root("content_type_id"), plan.ContentTypeID, state.ContentTypeID, &state.ContentTypeID)

	state.IDIdentityModel = NewIDIdentityModelFromMultipartID(state.SpaceID.ValueString(), state.EnvironmentID.ValueString(), state.ContentTypeID.ValueString())

	if !plan.ID.IsNull() && !plan.ID.IsUnknown() && !plan.ID.Equal(state.ID) {
		reconciler.diagnostics.AddAttributeError(path.Root("id"), "Editor Interface identity is inconsistent with its endpoint", "The planned legacy ID differs from the requested Editor Interface endpoint identity. Terraform retained the endpoint identity as the resource target and the remaining returned values as recovery state. Review or re-import the Editor Interface before applying again.")
	}

	candidateState := state
	if reconciler.compareSemantic(
		path.Root("editor_layout"), "Editor Interface layout", "Contentful returned a different Editor Interface layout",
		plan.EditorLayout.IsUnknown(), editorLayoutDiags,
		func() (bool, diag.Diagnostics) { return plan.EditorLayout.Equal(state.EditorLayout), nil },
	) {
		candidateState.EditorLayout = plan.EditorLayout
	}

	if reconciler.compareSemantic(
		path.Root("controls"), "Editor Interface controls", "Contentful returned different Editor Interface controls",
		plan.Controls.IsUnknown(), diag.Diagnostics{},
		func() (bool, diag.Diagnostics) {
			return editorInterfaceControlsEquivalent(ctx, plan.Controls, state.Controls)
		},
	) {
		candidateState.Controls = plan.Controls
	}

	if reconciler.compareSemantic(
		path.Root("group_controls"), "Editor Interface group controls", "Contentful returned different Editor Interface group controls",
		plan.GroupControls.IsUnknown(), diag.Diagnostics{},
		func() (bool, diag.Diagnostics) {
			return editorInterfaceGroupControlsEquivalent(ctx, plan.GroupControls, state.GroupControls)
		},
	) {
		candidateState.GroupControls = plan.GroupControls
	}

	if reconciler.compareSemantic(
		path.Root("editors"), "Editor Interface editors", "Contentful returned different Editor Interface editors",
		plan.Editors.IsUnknown(), diag.Diagnostics{},
		func() (bool, diag.Diagnostics) {
			return editorInterfaceWidgetsEquivalent(ctx, plan.Editors, state.Editors)
		},
	) {
		candidateState.Editors = plan.Editors
	}

	if reconciler.compareSemantic(
		path.Root("sidebar"), "Editor Interface sidebar", "Contentful returned a different Editor Interface sidebar",
		plan.Sidebar.IsUnknown(), diag.Diagnostics{},
		func() (bool, diag.Diagnostics) {
			return editorInterfaceWidgetsEquivalent(ctx, plan.Sidebar, state.Sidebar)
		},
	) {
		candidateState.Sidebar = plan.Sidebar
	}

	if !reconciler.diagnostics.HasError() {
		state = candidateState
	}

	return state, responseDiags, reconciler.diagnostics, !reconciler.identityMismatch
}

func editorInterfaceControlsEquivalent(ctx context.Context, planned, response TypedList[TypedObject[EditorInterfaceControlValue]]) (bool, diag.Diagnostics) {
	return orderedObjectListsEquivalent(planned, response, func(planned, response EditorInterfaceControlValue) (bool, diag.Diagnostics) {
		if !planned.FieldID.Equal(response.FieldID) || !planned.WidgetNamespace.Equal(response.WidgetNamespace) || !planned.WidgetID.Equal(response.WidgetID) {
			return false, nil
		}

		return normalizedJSONEquivalent(ctx, planned.Settings, response.Settings)
	})
}

func editorInterfaceGroupControlsEquivalent(ctx context.Context, planned, response TypedList[TypedObject[EditorInterfaceGroupControlValue]]) (bool, diag.Diagnostics) {
	return orderedObjectListsEquivalent(planned, response, func(planned, response EditorInterfaceGroupControlValue) (bool, diag.Diagnostics) {
		if !planned.GroupID.Equal(response.GroupID) || !planned.WidgetNamespace.Equal(response.WidgetNamespace) || !planned.WidgetID.Equal(response.WidgetID) {
			return false, nil
		}

		return normalizedJSONEquivalent(ctx, planned.Settings, response.Settings)
	})
}

func editorInterfaceWidgetsEquivalent(ctx context.Context, planned, response TypedList[TypedObject[EditorInterfaceWidgetValue]]) (bool, diag.Diagnostics) {
	return orderedObjectListsEquivalent(planned, response, func(planned, response EditorInterfaceWidgetValue) (bool, diag.Diagnostics) {
		if !planned.WidgetNamespace.Equal(response.WidgetNamespace) || !planned.WidgetID.Equal(response.WidgetID) || !planned.Disabled.Equal(response.Disabled) {
			return false, nil
		}

		return normalizedJSONEquivalent(ctx, planned.Settings, response.Settings)
	})
}
