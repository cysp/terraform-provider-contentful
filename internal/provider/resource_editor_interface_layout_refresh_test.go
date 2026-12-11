package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccEditorInterfaceResourceRefreshLayoutGroupItems(t *testing.T) {
	t.Parallel()

	const address = "contentful_editor_interface.test"

	server := newTestCMAServer(t)
	server.SetContentType("space", "master", "type", cm.ContentTypeRequestData{Name: "Type"})
	server.SetEditorInterface("space", "master", "type", cm.EditorInterfaceData{})

	var remote cm.EditorInterfaceData
	require.NoError(t, remote.UnmarshalJSON([]byte(testJSON(map[string]any{
		"editorLayout": []map[string]any{
			{"groupId": "outer-omitted", "name": "A"},
			{"groupId": "outer-empty", "name": "B", "items": []any{}},
			{"groupId": "parent", "name": "C", "items": []map[string]any{
				{"groupId": "inner-omitted", "name": "D"},
				{"groupId": "inner-empty", "name": "E", "items": []any{}},
			}},
		},
	}))))

	items := func(groupList tfjsonpath.Path, index int) tfjsonpath.Path {
		return groupList.AtSliceIndex(index).AtMapKey("group").AtMapKey("items")
	}
	layout := tfjsonpath.New("editor_layout")
	children := items(layout, 2)

	testAccMockedResource(t, server, resource.TestCase{Steps: []resource.TestStep{
		{Config: `
resource "contentful_editor_interface" "test" {
  space_id        = "space"
  environment_id  = "master"
  content_type_id = "type"
  editor_layout = [
    { group = { group_id = "outer-omitted", name = "A", items = [] } },
    { group = { group_id = "outer-empty", name = "B", items = [] } },
    { group = { group_id = "parent", name = "C", items = [
      { group = { group_id = "inner-omitted", name = "D", items = [] } },
      { group = { group_id = "inner-empty", name = "E", items = [] } }
    ] } }
  ]
}`},
		{
			PreConfig: func() {
				result, err := server.Handler().PutEditorInterface(t.Context(), &remote, cm.PutEditorInterfaceParams{
					SpaceID: "space", EnvironmentID: "master", ContentTypeID: "type", XContentfulVersion: 2,
				})
				require.NoError(t, err)
				require.IsType(t, &cm.EditorInterfaceStatusCode{}, result)
			},
			RefreshState:       true,
			ExpectNonEmptyPlan: true,
			RefreshPlanChecks: resource.RefreshPlanChecks{PostRefresh: []plancheck.PlanCheck{
				expectResponseStateInPlan{address: address, valuePath: items(layout, 0), value: nil},
				expectResponseStateInPlan{address: address, valuePath: items(layout, 1), value: []any{}},
				expectResponseStateInPlan{address: address, valuePath: items(children, 0), value: nil},
				expectResponseStateInPlan{address: address, valuePath: items(children, 1), value: []any{}},
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
			}},
		},
	}})
}
