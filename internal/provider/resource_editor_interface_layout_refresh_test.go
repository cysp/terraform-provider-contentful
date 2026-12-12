package provider_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccEditorInterfaceResourceRefreshLayoutGroupItems(t *testing.T) {
	t.Parallel()

	const address = "contentful_editor_interface.test"

	server := activatedArticleEditorInterface(t)
	recorder := &taxonomyRequestBodyRecorder{next: server}

	// Synthetic omission at both depths. The CMA client can decode this
	// response, but live omission of group items has not been established.
	// The repair must retain settings whose keys Terraform would normalize to the same string.
	var remote cm.EditorInterfaceData
	require.NoError(t, remote.UnmarshalJSON([]byte(testJSON(map[string]any{
		"controls": []map[string]any{{"fieldId": "title"}},
		"editors": []map[string]any{{
			"widgetNamespace": "app", "widgetId": "custom",
			"settings": map[string]any{"é": true, "e\u0301": false, "label": "Cafe\u0301"},
		}},
		"groupControls": []map[string]any{
			{"groupId": "outer-omitted", "widgetNamespace": "builtin", "widgetId": "topLevelTab"},
			{"groupId": "outer-empty", "widgetNamespace": "builtin", "widgetId": "topLevelTab"},
			{"groupId": "parent", "widgetNamespace": "builtin", "widgetId": "topLevelTab"},
		},
		"editorLayout": []map[string]any{
			{"groupId": "outer-omitted", "name": "A"},
			{"groupId": "outer-empty", "name": "B", "items": []any{}},
			{"groupId": "parent", "name": "C", "items": []map[string]any{
				{"groupId": "inner-omitted", "name": "D"},
				{"groupId": "inner-empty", "name": "E", "items": []any{}},
				{"fieldId": "title"},
			}},
		},
	}))))

	items := func(groupList tfjsonpath.Path, index int) tfjsonpath.Path {
		return groupList.AtSliceIndex(index).AtMapKey("group").AtMapKey("items")
	}
	layout := tfjsonpath.New("editor_layout")
	children := items(layout, 2)

	const interfaceConfig = `
resource "contentful_editor_interface" "test" {
  space_id        = "space"
  environment_id  = "master"
  content_type_id = "article"
  controls = [{ field_id = "title" }]
  lifecycle { ignore_changes = [%s] }
  %s
  group_controls = [for id in ["outer-omitted", "outer-empty", "parent"] : {
    group_id = id, widget_namespace = "builtin", widget_id = "topLevelTab"
  }]
  editor_layout = [
    { group = { group_id = "outer-omitted", name = "A", items = [] } },
    { group = { group_id = "outer-empty", name = "B", items = [] } },
    { group = { group_id = "parent", name = "C", items = [
      { group = { group_id = "inner-omitted", name = "D", items = [] } },
      { group = { group_id = "inner-empty", name = "E", items = [] } },
      { field = { field_id = "title" } }
    ] } }
  ]
}
output "item_count" {
  value = length(coalesce(contentful_editor_interface.test.editor_layout[0].group.items, []))
}`

	config := fmt.Sprintf(interfaceConfig, "editors", "")
	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{Config: config},
		{
			PreConfig: func() {
				result, err := server.Handler().PutEditorInterface(t.Context(), &remote, cm.PutEditorInterfaceParams{
					SpaceID: "space", EnvironmentID: "master", ContentTypeID: "article", XContentfulVersion: 2,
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
		{
			Config: fmt.Sprintf(interfaceConfig, "editors, editor_layout", ""),
			ConfigStateChecks: []statecheck.StateCheck{
				statecheck.ExpectKnownValue(address, items(layout, 0), knownvalue.Null()),
				statecheck.ExpectKnownOutputValue("item_count", knownvalue.Int64Exact(0)),
			},
		},
		{
			Config: fmt.Sprintf(interfaceConfig, "editors, editor_layout", "sidebar = []"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
			}},
			ExpectError: regexp.MustCompile(`Unexpected null editor layout items`),
		},
		{Config: config},
	}})

	puts := recorder.matchingRequests(http.MethodPut, "/content_types/article/editor_interface")
	require.Len(t, puts, 2)
	require.Equal(t, "1", puts[0].version)
	require.Equal(t, "3", puts[1].version)
	require.JSONEq(t, testJSON(map[string]any{
		"controls": []map[string]any{{"fieldId": "title"}},
		"editors": []map[string]any{{
			"widgetNamespace": "app", "widgetId": "custom",
			"settings": map[string]any{"é": true, "e\u0301": false, "label": "Cafe\u0301"},
		}},
		"groupControls": []map[string]any{
			{"groupId": "outer-omitted", "widgetNamespace": "builtin", "widgetId": "topLevelTab"},
			{"groupId": "outer-empty", "widgetNamespace": "builtin", "widgetId": "topLevelTab"},
			{"groupId": "parent", "widgetNamespace": "builtin", "widgetId": "topLevelTab"},
		},
		"editorLayout": []map[string]any{
			{"groupId": "outer-omitted", "name": "A", "items": []any{}},
			{"groupId": "outer-empty", "name": "B", "items": []any{}},
			{"groupId": "parent", "name": "C", "items": []map[string]any{
				{"groupId": "inner-omitted", "name": "D", "items": []any{}},
				{"groupId": "inner-empty", "name": "E", "items": []any{}},
				{"fieldId": "title"},
			}},
		},
	}), string(puts[1].body))
}
