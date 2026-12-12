package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEditorInterfaceResponsePreservesListPresence(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		editorInterface cm.EditorInterface
		expectedModel   EditorInterfaceModel
	}{
		"null": {
			editorInterface: cm.EditorInterface{
				Sys: cm.NewEditorInterfaceSys("space", "environment", "content_type", "null"),
			},
			expectedModel: EditorInterfaceModel{
				IDIdentityModel: NewIDIdentityModelFromMultipartID("space", "environment", "content_type"),
				EditorInterfaceIdentityModel: EditorInterfaceIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
					ContentTypeID: types.StringValue("content_type"),
				},
				EditorLayout:  NewTypedListNull[TypedObject[EditorInterfaceEditorLayoutItemValue]](),
				Controls:      NewTypedListNull[TypedObject[EditorInterfaceControlValue]](),
				GroupControls: NewTypedListNull[TypedObject[EditorInterfaceGroupControlValue]](),
				Sidebar:       NewTypedListNull[TypedObject[EditorInterfaceWidgetValue]](),
			},
		},
		"empty": {
			editorInterface: cm.EditorInterface{
				Sys:           cm.NewEditorInterfaceSys("space", "environment", "content_type", "empty"),
				EditorLayout:  cm.NewOptNilEditorInterfaceEditorLayoutItemArray([]cm.EditorInterfaceEditorLayoutItem{}),
				Controls:      cm.NewOptNilEditorInterfaceControlsItemArray([]cm.EditorInterfaceControlsItem{}),
				GroupControls: cm.NewOptNilEditorInterfaceGroupControlsItemArray([]cm.EditorInterfaceGroupControlsItem{}),
				Sidebar:       cm.NewOptNilEditorInterfaceWidgetArray([]cm.EditorInterfaceWidget{}),
			},
			expectedModel: EditorInterfaceModel{
				IDIdentityModel: NewIDIdentityModelFromMultipartID("space", "environment", "content_type"),
				EditorInterfaceIdentityModel: EditorInterfaceIdentityModel{
					SpaceID:       types.StringValue("space"),
					EnvironmentID: types.StringValue("environment"),
					ContentTypeID: types.StringValue("content_type"),
				},
				EditorLayout:  NewTypedList([]TypedObject[EditorInterfaceEditorLayoutItemValue]{}),
				Controls:      NewTypedList([]TypedObject[EditorInterfaceControlValue]{}),
				GroupControls: NewTypedList([]TypedObject[EditorInterfaceGroupControlValue]{}),
				Sidebar:       NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{}),
			},
		},
	}

	nilBacked := tests["empty"]
	nilBacked.editorInterface.EditorLayout = cm.NewOptNilEditorInterfaceEditorLayoutItemArray(nil)
	nilBacked.editorInterface.Controls = cm.NewOptNilEditorInterfaceControlsItemArray(nil)
	nilBacked.editorInterface.GroupControls = cm.NewOptNilEditorInterfaceGroupControlsItemArray(nil)
	nilBacked.editorInterface.Sidebar = cm.NewOptNilEditorInterfaceWidgetArray(nil)
	tests["present with nil backing slices"] = nilBacked

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model, modelDiags := NewEditorInterfaceResourceModelFromResponse(t.Context(), test.editorInterface)

			assert.Equal(t, test.expectedModel, model)
			assert.Empty(t, modelDiags)
		})
	}
}

func TestEditorInterfaceResponseProjectsWidgetValues(t *testing.T) {
	t.Parallel()

	response := cm.EditorInterface{
		Sys: cm.NewEditorInterfaceSys("space", "environment", "content-type", "default"),
		Controls: cm.NewOptNilEditorInterfaceControlsItemArray([]cm.EditorInterfaceControlsItem{{
			FieldId: "title", WidgetNamespace: cm.NewOptString("builtin"), WidgetId: cm.NewOptString("singleLine"),
			Settings: []byte(testJSON(map[string]any{"helpText": "Title"})),
		}}),
		GroupControls: cm.NewOptNilEditorInterfaceGroupControlsItemArray([]cm.EditorInterfaceGroupControlsItem{{
			GroupId: "details", WidgetNamespace: cm.NewOptString("builtin"), WidgetId: cm.NewOptString("fieldset"),
			Settings: []byte(testJSON(map[string]any{"collapsed": true})),
		}}),
		Sidebar: cm.NewOptNilEditorInterfaceWidgetArray([]cm.EditorInterfaceWidget{{
			WidgetNamespace: "app", WidgetId: "custom", Disabled: cm.NewOptBool(true),
			Settings: []byte(`{"label":"Cafe\u0301","é":true,"e\u0301":false}`),
		}}),
	}

	actual, diags := NewEditorInterfaceResourceModelFromResponse(t.Context(), response)

	require.Empty(t, diags)
	assert.Equal(t, EditorInterfaceModel{
		ID:            types.StringValue("space/environment/content-type"),
		SpaceID:       types.StringValue("space"),
		EnvironmentID: types.StringValue("environment"),
		ContentTypeID: types.StringValue("content-type"),
		Controls: NewTypedList([]TypedObject[EditorInterfaceControlValue]{NewTypedObject(EditorInterfaceControlValue{
			FieldID: types.StringValue("title"), WidgetNamespace: types.StringValue("builtin"), WidgetID: types.StringValue("singleLine"),
			Settings: jsontypes.NewNormalizedValue(testJSON(map[string]any{"helpText": "Title"})),
		})}),
		GroupControls: NewTypedList([]TypedObject[EditorInterfaceGroupControlValue]{NewTypedObject(EditorInterfaceGroupControlValue{
			GroupID: types.StringValue("details"), WidgetNamespace: types.StringValue("builtin"), WidgetID: types.StringValue("fieldset"),
			Settings: jsontypes.NewNormalizedValue(testJSON(map[string]any{"collapsed": true})),
		})}),
		Sidebar: NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{NewTypedObject(EditorInterfaceWidgetValue{
			WidgetNamespace: types.StringValue("app"), WidgetID: types.StringValue("custom"), Disabled: types.BoolValue(true),
			Settings: jsontypes.NewNormalizedValue(`{"e\u0301":false,"label":"Cafe\u0301","\u00e9":true}`),
		})}),
	}, actual)
}

func TestEditorInterfaceReconcilesEditorTabs(t *testing.T) {
	t.Parallel()

	plan := completeEditorInterfaceMutationPlan()
	app := NewTypedObject(EditorInterfaceWidgetValue{
		WidgetNamespace: types.StringValue("app"), WidgetID: types.StringValue("custom"),
		Settings: jsontypes.NewNormalizedValue(`{ "z":0, "a":false }`),
	})
	builtin := NewTypedObject(EditorInterfaceWidgetValue{
		WidgetNamespace: types.StringValue("editor-builtin"), WidgetID: types.StringValue("default-editor"),
		Disabled: types.BoolValue(true),
	})
	plan.Editors = NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{app, builtin})
	response := completeEditorInterfaceMutationResponse()
	response.Editors = []cm.EditorInterfaceWidget{
		{WidgetNamespace: "app", WidgetId: "custom", Settings: []byte(`{"a":false,"z":0}`)},
		{WidgetNamespace: "editor-builtin", WidgetId: "default-editor", Disabled: cm.NewOptBool(true)},
	}
	state, responseDiags, consistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), response, plan)
	require.Empty(t, responseDiags)
	require.Empty(t, consistencyDiags)
	require.True(t, plan.Editors.Equal(state.Editors))

	requireMismatch := func(first, second cm.EditorInterfaceWidget) EditorInterfaceWidgetValue {
		t.Helper()

		changed := response
		changed.Editors = []cm.EditorInterfaceWidget{first, second}
		recovery, projectionDiags, mismatchDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), changed, plan)
		require.Empty(t, projectionDiags)
		require.Equal(t, []string{"editors"}, attributeDiagnosticPaths(t, mismatchDiags))
		require.Len(t, recovery.Editors.Elements(), 2)

		return recovery.Editors.Elements()[0].Value()
	}

	returnedApp, returnedBuiltin := response.Editors[0], response.Editors[1]
	otherApp := returnedApp
	otherApp.WidgetId = "other"
	require.Equal(t, "other", requireMismatch(otherApp, returnedBuiltin).WidgetID.ValueString())

	extension := returnedApp
	extension.WidgetNamespace = "extension"
	require.Equal(t, "extension", requireMismatch(extension, returnedBuiltin).WidgetNamespace.ValueString())

	changedSettings := returnedApp
	changedSettings.Settings = []byte(`{"a":true,"z":0}`)
	require.Equal(t, `{"a":true,"z":0}`, requireMismatch(changedSettings, returnedBuiltin).Settings.ValueString())

	// A returned false where the plan omitted disabled is an observable change.
	enabled := returnedApp
	enabled.Disabled = cm.NewOptBool(false)
	recovered := requireMismatch(enabled, returnedBuiltin)
	require.Equal(t, types.BoolValue(false), recovered.Disabled)
	require.Equal(t, `{"a":false,"z":0}`, recovered.Settings.ValueString())

	require.Equal(t, "default-editor", requireMismatch(returnedBuiltin, returnedApp).WidgetID.ValueString())
}

func TestEditorInterfaceLegacyEditorProjection(t *testing.T) {
	t.Parallel()

	sys := cm.NewEditorInterfaceSys("space", "master", "article", "default")
	legacy := map[string]any{
		"widgetNamespace": "app", "widgetId": "custom", "disabled": false,
		"settings": map[string]any{"title": "Article"},
	}

	var response cm.EditorInterface
	require.NoError(t, response.UnmarshalJSON([]byte(testJSON(map[string]any{"sys": &sys, "editor": legacy}))))

	disabledDefault := NewTypedObject(EditorInterfaceWidgetValue{
		WidgetNamespace: types.StringValue("editor-builtin"), WidgetID: types.StringValue("default-editor"), Disabled: types.BoolValue(true),
	})
	tabs := NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{
		NewTypedObject(EditorInterfaceWidgetValue{
			WidgetNamespace: types.StringValue("app"), WidgetID: types.StringValue("custom"),
			Disabled: types.BoolValue(false), Settings: jsontypes.NewNormalizedValue(testJSON(map[string]any{"title": "Article"})),
		}),
		disabledDefault,
	})
	model, diags := NewEditorInterfaceResourceModelFromResponse(t.Context(), response)
	require.Empty(t, diags)
	require.Equal(t, tabs, model.Editors)

	// A legacy response to an intentional reset must surface the contradiction.
	plan := model
	plan.Editors = NewTypedListNull[TypedObject[EditorInterfaceWidgetValue]]()
	state, responseDiags, consistencyDiags, _ := ReconcileEditorInterfaceMutationResponse(t.Context(), response, plan)
	require.Empty(t, responseDiags)
	require.Equal(t, []string{"editors"}, attributeDiagnosticPaths(t, consistencyDiags))
	require.Equal(t, tabs, state.Editors)

	// Even a present empty array takes precedence over a singular override.
	response.Editors = []cm.EditorInterfaceWidget{}
	model, diags = NewEditorInterfaceResourceModelFromResponse(t.Context(), response)
	require.Empty(t, diags)
	require.False(t, model.Editors.IsNull())
	require.False(t, model.Editors.IsUnknown())
	require.Empty(t, model.Editors.Elements())

	for _, editor := range []cm.EditorInterfaceWidget{
		{WidgetNamespace: "editor-builtin", WidgetId: "reference-tree"},
		{WidgetNamespace: "editor-builtin", WidgetId: "tags-editor"},
		{WidgetNamespace: "extension", WidgetId: "default-editor"},
	} {
		t.Run(editor.WidgetNamespace+"/"+editor.WidgetId, func(t *testing.T) {
			t.Parallel()

			override := cm.EditorInterface{Sys: sys}
			override.Editor.SetTo(editor)
			projected, diagnostics := NewEditorInterfaceResourceModelFromResponse(t.Context(), override)
			require.Empty(t, diagnostics)
			require.Equal(t, NewTypedList([]TypedObject[EditorInterfaceWidgetValue]{
				NewTypedObject(EditorInterfaceWidgetValue{
					WidgetNamespace: types.StringValue(editor.WidgetNamespace), WidgetID: types.StringValue(editor.WidgetId),
				}),
				disabledDefault,
			}), projected.Editors)
		})
	}

	builtin := cm.EditorInterface{Sys: sys}
	builtin.Editor.SetTo(cm.EditorInterfaceWidget{WidgetNamespace: "editor-builtin", WidgetId: "default-editor"})
	model, diags = NewEditorInterfaceResourceModelFromResponse(t.Context(), builtin)
	require.Empty(t, diags)
	require.Len(t, model.Editors.Elements(), 1)
	tab := model.Editors.Elements()[0].Value()
	require.Equal(t, "editor-builtin", tab.WidgetNamespace.ValueString())
	require.Equal(t, "default-editor", tab.WidgetID.ValueString())
	require.True(t, tab.Disabled.IsNull())
}
