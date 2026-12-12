package provider_test

import (
	"encoding/json"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	. "github.com/cysp/terraform-provider-contentful/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEditorLayoutGroupItemPreservesFieldItemAsKnownNull(t *testing.T) {
	t.Parallel()

	actual, diags := NewEditorInterfaceEditorLayoutItemGroupValueFromResponse(
		t.Context(),
		path.Root("editor_layout"),
		cm.NewEditorInterfaceEditorLayoutFieldItemEditorInterfaceEditorLayoutItem(cm.EditorInterfaceEditorLayoutFieldItem{FieldId: "title"}),
	)

	assert.False(t, diags.HasError())
	assert.Len(t, diags.Warnings(), 1)
	assert.Equal(t, []string{"editor_layout"}, attributeWarningPaths(t, diags))
	assert.True(t, actual.IsNull())
}

func TestEditorLayoutNestedGroupItemFieldFromFieldItem(t *testing.T) {
	t.Parallel()

	actual, diags := NewEditorInterfaceEditorLayoutItemGroupItemGroupItemFieldValueFromResponse(
		t.Context(),
		path.Root("items"),
		cm.NewEditorInterfaceEditorLayoutFieldItemEditorInterfaceEditorLayoutItem(cm.EditorInterfaceEditorLayoutFieldItem{FieldId: "title"}),
	)

	assert.Empty(t, diags)
	assert.Equal(t, NewTypedObject(EditorInterfaceLayoutFieldValue{
		FieldID: types.StringValue("title"),
	}), actual)
}

func TestEditorLayoutResponseWarnsAtUnsupportedNestedGroup(t *testing.T) {
	t.Parallel()

	group := func(id string, items ...map[string]any) map[string]any {
		return map[string]any{"groupId": id, "name": id, "items": items}
	}
	inner := group("inner",
		map[string]any{"fieldId": "title"},
		group("unsupported", map[string]any{"fieldId": "body"}),
	)
	sys := cm.NewEditorInterfaceSys("space", "environment", "article", "default")
	body := testJSON(map[string]any{"sys": &sys, "editorLayout": []any{group("outer", inner)}})

	var response cm.EditorInterface
	require.NoError(t, json.Unmarshal([]byte(body), &response))

	model, diags := NewEditorInterfaceResourceModelFromResponse(t.Context(), response)
	require.False(t, diags.HasError())
	assert.Equal(t, []string{"editor_layout[0].group.items[0].group.items[1]"}, attributeWarningPaths(t, diags))

	outerItems := model.EditorLayout.Elements()[0].Value().Group.Value().Items
	innerItems := outerItems.Elements()[0].Value().Group.Value().Items.Elements()
	require.Len(t, innerItems, 2)
	assert.Equal(t, types.StringValue("title"), innerItems[0].Value().Field.Value().FieldID)
	assert.True(t, innerItems[1].Value().Field.IsNull())
}

func TestEditorLayoutPreservesUnknownItemTypesAndListPositions(t *testing.T) {
	t.Parallel()

	itemPath := path.Root("editor_layout").AtListIndex(0)
	item := cm.EditorInterfaceEditorLayoutItem{
		Type: cm.EditorInterfaceEditorLayoutItemType("unknown"),
	}

	groupItem, groupItemDiags := NewEditorInterfaceEditorLayoutItemValueFromResponse(t.Context(), itemPath, item)
	assert.False(t, groupItemDiags.HasError())
	assert.Len(t, groupItemDiags.Warnings(), 1)
	assert.Equal(t, []string{itemPath.String()}, attributeWarningPaths(t, groupItemDiags))
	assert.False(t, groupItem.IsNull())
	assert.True(t, groupItem.Value().Field.IsNull())
	assert.True(t, groupItem.Value().Group.IsNull())

	topLevelGroup, topLevelGroupDiags := NewEditorInterfaceEditorLayoutItemGroupValueFromResponse(t.Context(), itemPath, item)
	assert.False(t, topLevelGroupDiags.HasError())
	assert.Len(t, topLevelGroupDiags.Warnings(), 1)
	assert.Equal(t, []string{itemPath.String()}, attributeWarningPaths(t, topLevelGroupDiags))
	assert.True(t, topLevelGroup.IsNull())

	nestedField, nestedFieldDiags := NewEditorInterfaceEditorLayoutItemGroupItemGroupItemFieldValueFromResponse(t.Context(), itemPath, item)
	assert.False(t, nestedFieldDiags.HasError())
	assert.Len(t, nestedFieldDiags.Warnings(), 1)
	assert.Equal(t, []string{itemPath.String()}, attributeWarningPaths(t, nestedFieldDiags))
	assert.True(t, nestedField.IsNull())

	layout, layoutDiags := NewEditorInterfaceEditorLayoutListValueFromResponse(t.Context(), path.Root("editor_layout"), cm.NewOptNilEditorInterfaceEditorLayoutItemArray([]cm.EditorInterfaceEditorLayoutItem{item}))
	assert.False(t, layoutDiags.HasError())
	assert.Len(t, layoutDiags.Warnings(), 1)
	assert.Equal(t, []string{itemPath.String()}, attributeWarningPaths(t, layoutDiags))
	assert.False(t, layout.IsNull())
	require.Len(t, layout.Elements(), 1)
	assert.True(t, layout.Elements()[0].Value().Group.IsNull())
}
