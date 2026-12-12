package provider_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

func TestAccEditorInterfaceResourceEditors(t *testing.T) {
	skipWhenNotMocked(t)

	server := activatedArticleEditorInterface(t)
	customized, err := server.Handler().PutEditorInterface(t.Context(), &cm.EditorInterfaceData{
		Controls: cm.NewOptNilEditorInterfaceControlsItemArray([]cm.EditorInterfaceControlsItem{{FieldId: "title"}}),
		Editors: []cm.EditorInterfaceWidget{
			{WidgetNamespace: "editor-builtin", WidgetId: "default-editor", Disabled: cm.NewOptBool(true)},
			{WidgetNamespace: "app", WidgetId: "custom", Settings: []byte(testJSON(map[string]any{"title": "Article"}))},
		},
	}, cm.PutEditorInterfaceParams{
		SpaceID: "space", EnvironmentID: "master", ContentTypeID: "article", XContentfulVersion: 1,
	})
	require.NoError(t, err)
	require.IsType(t, &cm.EditorInterfaceStatusCode{}, customized)

	recorder := &taxonomyRequestBodyRecorder{next: server}
	api := httptest.NewServer(recorder)
	t.Cleanup(api.Close)
	t.Setenv("CONTENTFUL_URL", api.URL)
	t.Setenv("CONTENTFUL_MANAGEMENT_ACCESS_TOKEN", cmt.ValidAccessToken)
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")

	const address = "contentful_editor_interface.test"

	const resourceConfig = `resource "contentful_editor_interface" "test" {
		space_id = "space"
		environment_id = "master"
		content_type_id = "article"
		controls = [{ field_id = "title" }]
	`

	const prefix = `terraform {
		required_providers {
			contentful = { source = "cysp/contentful" }
		}
	}
	` + resourceConfig

	const omitted = prefix + "}"

	const releasedVersion = "= 0.3.4"

	const releasedConfig = `terraform {
		required_providers {
			contentful = { source = "cysp/contentful", version = "` + releasedVersion + `" }
		}
	}
	` + resourceConfig + "}"

	const configured = `editors = [
		{ widget_namespace = "editor-builtin", widget_id = "default-editor", disabled = true },
		{ widget_namespace = "app", widget_id = "custom", settings = jsonencode({title="Article"}) }
	]`

	const reordered = `editors = [
		{ widget_namespace = "app", widget_id = "custom", settings = jsonencode({title="Article", count=2, visible=false}) },
		{ widget_namespace = "editor-builtin", widget_id = "default-editor", disabled = false }
	]`

	released := map[string]resource.ExternalProvider{
		"contentful": {Source: "registry.terraform.io/cysp/contentful", VersionConstraint: releasedVersion},
	}
	candidate := makeTestAccProtoV6ProviderFactories(testProviderOptionsWithHTTPServer(api)...)

	releasedImport := resource.TestStep{
		ExternalProviders: released, Config: releasedConfig, ResourceName: address, ImportState: true,
		ImportStateId: "space/master/article", ImportStatePersist: true,
		ImportStateCheck: testAccImportAttributes(map[string]string{"controls.0.field_id": "title"}, "editors.#"),
	}

	resource.Test(t, validateAcceptanceTestCase(t, resource.TestCase{
		Steps: []resource.TestStep{
			releasedImport,
			{ExternalProviders: released, Config: releasedConfig, PlanOnly: true},
			{
				ProtoV6ProviderFactories: candidate, Config: omitted, PlanOnly: true, ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
					plancheck.ExpectKnownValue(address, tfjsonpath.New("editors"), knownvalue.Null()),
				}},
			},
			{
				ProtoV6ProviderFactories: candidate, Config: prefix + configured + "\n}",
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop),
				}},
			},
		},
	}))

	resource.Test(t, validateAcceptanceTestCase(t, resource.TestCase{
		Steps: []resource.TestStep{
			releasedImport,
			{ProtoV6ProviderFactories: candidate, Config: prefix + "lifecycle { ignore_changes = [editors] }\n sidebar = []\n}"},
		},
	}))

	resource.Test(t, validateAcceptanceTestCase(t, resource.TestCase{
		Steps: []resource.TestStep{
			releasedImport,
			{ProtoV6ProviderFactories: candidate, Config: prefix + configured + "\n}"},
		},
	}))

	resource.Test(t, validateAcceptanceTestCase(t, resource.TestCase{
		ProtoV6ProviderFactories: candidate,
		Steps: []resource.TestStep{
			{
				Config: omitted, ResourceName: address, ImportState: true,
				ImportStateId: "space/master/article", ImportStatePersist: true,
				ImportStateCheck: testAccImportAttributes(map[string]string{
					"editors.#": "2", "editors.0.widget_id": "default-editor", "editors.0.disabled": "true",
					"editors.1.widget_namespace": "app", "editors.1.widget_id": "custom", "editors.1.settings": `{"title":"Article"}`,
				}, "editors.1.disabled", "editors.0.settings"),
			},
			{Config: prefix + reordered + "\n}"},
			{Config: prefix + reordered + "\n sidebar = []\n}"},
			{Config: prefix + "sidebar = []\n}"},
		},
	}))

	requests := recorder.matchingRequests(http.MethodPut, "/content_types/article/editor_interface")
	require.Len(t, requests, 5)

	controls := []map[string]any{{"fieldId": "title"}}
	originalEditors := []map[string]any{
		{"widgetNamespace": "editor-builtin", "widgetId": "default-editor", "disabled": true},
		{"widgetNamespace": "app", "widgetId": "custom", "settings": map[string]any{"title": "Article"}},
	}
	editors := []map[string]any{
		{"widgetNamespace": "app", "widgetId": "custom", "settings": map[string]any{"title": "Article", "count": 2, "visible": false}},
		{"widgetNamespace": "editor-builtin", "widgetId": "default-editor", "disabled": false},
	}

	for index, expected := range []struct {
		version string
		body    map[string]any
	}{
		{"2", map[string]any{"controls": controls, "editors": originalEditors, "sidebar": []any{}}},
		{"3", map[string]any{"controls": controls, "editors": originalEditors}},
		{"4", map[string]any{"controls": controls, "editors": editors}},
		{"5", map[string]any{"controls": controls, "editors": editors, "sidebar": []any{}}},
		{"6", map[string]any{"controls": controls, "sidebar": []any{}}},
	} {
		require.Equal(t, expected.version, requests[index].version)
		require.JSONEq(t, testJSON(expected.body), string(requests[index].body))
	}
}

func activatedArticleEditorInterface(t *testing.T) *cmt.Server {
	t.Helper()

	server := newTestCMAServer(t)
	server.SetContentType("space", "master", "article", cm.ContentTypeRequestData{
		Name: "Article", DisplayField: "title",
		Fields: []cm.ContentTypeRequestDataFieldsItem{{ID: "title", Name: "Title", Type: "Symbol"}},
	})
	activated, err := server.Handler().ActivateContentType(t.Context(), cm.ActivateContentTypeParams{
		SpaceID: "space", EnvironmentID: "master", ContentTypeID: "article", XContentfulVersion: 1,
	})
	require.NoError(t, err)
	require.IsType(t, &cm.ContentTypeStatusCode{}, activated)

	return server
}

func TestAccEditorInterfaceResourceLegacyEditor(t *testing.T) {
	t.Parallel()

	server := activatedArticleEditorInterface(t)
	adapter := &mutationJSONResponseAdapter{delegate: server}
	recorder := &taxonomyRequestBodyRecorder{next: adapter}
	api := httptest.NewServer(recorder)
	t.Cleanup(api.Close)
	runtime := newTerraformTestRuntime(t)
	runtime.providerURL = api.URL

	const config = `resource "contentful_editor_interface" "test" {
  space_id = "space"
  environment_id = "master"
  content_type_id = "article"
  controls = [{ field_id = "title" }]
`

	const (
		ignoreEditorChanges = config + "  lifecycle { ignore_changes = [editors] }\n"
		configured          = config + `  editors = [
    {widget_namespace = "extension", widget_id = %[1]q, settings = jsonencode({devMode = false})},
    {widget_namespace = "editor-builtin", widget_id = "default-editor", disabled = true}
  ]
`
	)

	// The mock stores the version and controls. Only the GET fixture adds
	// the legacy response-only member.
	nextLegacyRead := func(id string) {
		adapter.mutateNext(http.MethodGet, func(response map[string]any) {
			response["editor"] = map[string]any{
				"widgetNamespace": "extension", "widgetId": id, "settings": map[string]any{"devMode": false},
			}
		})
	}

	runtime.writeConfig(t, fmt.Sprintf(configured, "custom")+"}")
	nextLegacyRead("custom")

	output, err := runtime.run(t.Context(), "import", "-input=false", "contentful_editor_interface.test", "space/master/article")
	require.NoError(t, err, output)

	// Check import before any further Read can replace the imported state.
	output, err = runtime.run(t.Context(), "plan", "-refresh=false", "-detailed-exitcode", "-input=false")
	require.NoError(t, err, output)

	// An external edit changes both the editor and the version. The next
	// write must use both refreshed values even when apply skips refresh.
	result, err := server.Handler().PutEditorInterface(t.Context(), &cm.EditorInterfaceData{
		Controls: cm.NewOptNilEditorInterfaceControlsItemArray([]cm.EditorInterfaceControlsItem{{FieldId: "title"}}),
	}, cm.PutEditorInterfaceParams{
		SpaceID: "space", EnvironmentID: "master", ContentTypeID: "article", XContentfulVersion: 1,
	})
	require.NoError(t, err)
	require.IsType(t, &cm.EditorInterfaceStatusCode{}, result)

	runtime.writeConfig(t, ignoreEditorChanges+"}")
	nextLegacyRead("updated")

	output, err = runtime.run(t.Context(), "apply", "-refresh-only", "-auto-approve", "-input=false")
	require.NoError(t, err, output)

	const endpoint = "/content_types/article/editor_interface"
	require.Empty(t, recorder.matchingRequests(http.MethodPut, endpoint))

	runtime.writeConfig(t, ignoreEditorChanges+"  sidebar = []\n}")
	recorder.reset()

	output, err = runtime.run(t.Context(), "apply", "-refresh=false", "-auto-approve", "-input=false")
	require.NoError(t, err, output)
	require.Empty(t, recorder.matchingRequests(http.MethodGet, endpoint))
	puts := recorder.matchingRequests(http.MethodPut, endpoint)
	require.Len(t, puts, 1)
	require.Equal(t, "2", puts[0].version)
	require.JSONEq(t, testJSON(map[string]any{
		"controls": []map[string]any{{"fieldId": "title"}}, "sidebar": []any{},
		"editors": []map[string]any{
			{"widgetNamespace": "extension", "widgetId": "updated", "settings": map[string]any{"devMode": false}},
			{"widgetNamespace": "editor-builtin", "widgetId": "default-editor", "disabled": true},
		},
	}), string(puts[0].body))
	runtime.writeConfig(t, fmt.Sprintf(configured, "updated")+"  sidebar = []\n}")
	output, err = runtime.run(t.Context(), "plan", "-detailed-exitcode", "-input=false")
	require.NoError(t, err, output)
}
