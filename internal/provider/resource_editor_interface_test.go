package provider_test

import (
	"maps"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

type editorInterfaceRequestRecorder struct {
	next http.Handler

	mu       sync.Mutex
	requests []string
}

func (h *editorInterfaceRequestRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/editor_interface") {
		request := r.Method
		if r.Method == http.MethodPut {
			request += ":" + r.Header.Get("X-Contentful-Version")
		}

		h.mu.Lock()
		h.requests = append(h.requests, request)
		h.mu.Unlock()
	}

	h.next.ServeHTTP(w, r)
}

const editorInterfaceInitialConfig = `
resource "contentful_editor_interface" "test" {
  space_id        = "0p38pssr0fi3"
  environment_id  = "test"
  content_type_id = "author"
  controls        = []
}
`

func (h *editorInterfaceRequestRecorder) Requests() []string {
	h.mu.Lock()
	defer h.mu.Unlock()

	return append([]string(nil), h.requests...)
}

func TestAccEditorInterfaceResourceRefreshNestedGroup(t *testing.T) {
	t.Parallel()

	const address = "contentful_editor_interface.test"

	server := activatedArticleEditorInterface(t)
	nested := tfjsonpath.New("editor_layout").AtSliceIndex(0).AtMapKey("group").
		AtMapKey("items").AtSliceIndex(0).AtMapKey("group")

	testAccMockedResource(t, server, resource.TestCase{Steps: []resource.TestStep{{
		ConfigDirectory: config.TestNameDirectory(),
		ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{
			expectPriorValue(address, nested, knownvalue.ObjectPartial(map[string]knownvalue.Check{
				"group_id": knownvalue.StringExact("nested"),
				"items": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
					"field": knownvalue.ObjectPartial(map[string]knownvalue.Check{"field_id": knownvalue.StringExact("title")}),
				})}),
			})),
		}},
	}}})
}

//nolint:paralleltest
func TestAccEditorInterfaceResourceImport(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("author"),
	}

	server.SetContentType("0p38pssr0fi3", "test", "author", cm.ContentTypeRequestData{
		Name: "Author",
	})

	server.SetEditorInterface("0p38pssr0fi3", "test", "author", cm.EditorInterfaceData{})

	minimalConfig := config.StaticDirectory("testdata/editor_interface_resource/minimal")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    minimalConfig,
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_editor_interface.test",
				ImportState:     true,
				ImportStateId:   "a",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_editor_interface.test",
				ImportState:     true,
				ImportStateId:   "a/b",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: minimalConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_editor_interface.test",
				ImportState:     true,
				ImportStateId:   "a/b/c/d",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory:  minimalConfig,
				ConfigVariables:  configVariables,
				ResourceName:     "contentful_editor_interface.test",
				ImportState:      true,
				ImportStateId:    "0p38pssr0fi3/test/author",
				ImportStateCheck: testAccImportAttributes(map[string]string{"id": "0p38pssr0fi3/test/author", "space_id": "0p38pssr0fi3", "environment_id": "test", "content_type_id": "author"}),
			},
		},
	})
}

//nolint:paralleltest
func TestAccEditorInterfaceResourceCreateNotFoundEnvironment(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("nonexistent"),
		"content_type_id": config.StringVariable("nonexistent"),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/editor_interface_resource/minimal"),
				ConfigVariables: configVariables,
				ExpectError:     regexp.MustCompile(`Failed to create editor interface`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccEditorInterfaceResourceCreateNotFoundContentType(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("nonexistent"),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/editor_interface_resource/minimal"),
				ConfigVariables: configVariables,
				ExpectError:     regexp.MustCompile(`Failed to create editor interface`),
			},
		},
	})
}

func TestAccEditorInterfaceResourceCreateManagesInitialInterface(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.SetContentType("0p38pssr0fi3", "test", "author", cm.ContentTypeRequestData{Name: "Author"})
	server.SetEditorInterface("0p38pssr0fi3", "test", "author", cm.EditorInterfaceData{})

	handler := &editorInterfaceRequestRecorder{next: server}
	testAccMockedResource(t, handler, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: editorInterfaceInitialConfig,
			},
		},
	})

	require.Equal(t, []string{"PUT:1", "GET"}, handler.Requests())
}

func TestAccEditorInterfaceResourceCreateAfterContentTypeUpdateUsesVersionOffset(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	handler := &editorInterfaceRequestRecorder{next: server}
	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("author"),
	}

	testAccMockedResource(t, handler, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
			},
		},
	})

	require.Equal(t, []string{"PUT:2", "GET"}, handler.Requests())
}

//nolint:paralleltest
func TestAccEditorInterfaceResourceUpdate(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("author"),
	}

	server.SetContentType("0p38pssr0fi3", "test", "author", cm.ContentTypeRequestData{
		Name: "Author",
	})

	server.SetEditorInterface("0p38pssr0fi3", "test", "author", cm.EditorInterfaceData{})

	minimalConfig := config.StaticDirectory("testdata/editor_interface_resource/minimal")
	sidebarConfig := config.StaticDirectory("testdata/editor_interface_resource/sidebar_with_settings")

	initialSettings := maps.Clone(configVariables)
	initialSettings["sidebar_settings"] = config.MapVariable(map[string]config.Variable{"foo": config.StringVariable("bar")})
	updatedSettings := maps.Clone(configVariables)
	updatedSettings["sidebar_settings"] = config.MapVariable(map[string]config.Variable{"bar": config.StringVariable("baz")})

	settings := tfjsonpath.New("sidebar").AtSliceIndex(0).AtMapKey("settings")

	const address = "contentful_editor_interface.test"

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    minimalConfig,
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory:    minimalConfig,
				ConfigVariables:    configVariables,
				ResourceName:       "contentful_editor_interface.test",
				ImportState:        true,
				ImportStateId:      "0p38pssr0fi3/test/author",
				ImportStatePersist: true,
			},
			{
				ConfigDirectory: sidebarConfig,
				ConfigVariables: initialSettings,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, settings, knownvalue.StringExact(testJSON(map[string]any{"foo": "bar"}))),
				},
			},
			{
				ConfigDirectory: sidebarConfig,
				ConfigVariables: updatedSettings,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, settings, knownvalue.StringExact(testJSON(map[string]any{"bar": "baz"}))),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/editor_interface_resource/sidebar_without_settings"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, settings, knownvalue.Null()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/editor_interface_resource/layout"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(address, tfjsonpath.New("editor_layout").AtSliceIndex(0).AtMapKey("group").AtMapKey("items").AtSliceIndex(1).AtMapKey("group").AtMapKey("group_id"), knownvalue.StringExact("bio")),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("group_controls").AtSliceIndex(1).AtMapKey("settings"), knownvalue.StringExact(testJSON(map[string]any{"collapsedByDefault": false, "helpText": ""}))),
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccEditorInterfaceResourceUpdateWithContentType(t *testing.T) {
	parallelWhenMocked(t)

	const address = "contentful_editor_interface.test"

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable(contentTypeID),
	}

	defaultEditor := config.ObjectVariable(map[string]config.Variable{
		"widget_namespace": config.StringVariable("editor-builtin"),
		"widget_id":        config.StringVariable("default-editor"),
		"disabled":         config.BoolVariable(false),
	})
	referenceTree := config.ObjectVariable(map[string]config.Variable{
		"widget_namespace": config.StringVariable("editor-builtin"),
		"widget_id":        config.StringVariable("reference-tree"),
		"settings":         config.StringVariable(testJSON(map[string]any{"title": "References", "depth": 2, "expanded": false})),
	})
	tagsEditor := config.ObjectVariable(map[string]config.Variable{
		"widget_namespace": config.StringVariable("editor-builtin"),
		"widget_id":        config.StringVariable("tags-editor"),
		"disabled":         config.BoolVariable(true),
	})
	initial := maps.Clone(configVariables)
	initial["editors"] = config.ListVariable(defaultEditor, referenceTree, tagsEditor)
	reordered := maps.Clone(configVariables)
	reordered["editors"] = config.ListVariable(referenceTree, defaultEditor, tagsEditor)

	addField := maps.Clone(configVariables)
	addField["content_type_additional_fields"] = config.ListVariable(config.StringVariable("a"))
	addAnotherField := maps.Clone(configVariables)
	addAnotherField["content_type_additional_fields"] = config.ListVariable(config.StringVariable("a"), config.StringVariable("b"))

	editorUpdate := []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
	}
	updateWithActivation := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
	}}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{ConfigDirectory: config.TestNameDirectory(), ConfigVariables: initial},
			{
				ConfigDirectory:  config.TestNameDirectory(),
				ConfigVariables:  reordered,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: editorUpdate},
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   reordered,
				ResourceName:      address,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: editorUpdate,
					PostApplyPostRefresh: []plancheck.PlanCheck{
						expectPriorValue(address, tfjsonpath.New("editors"), knownvalue.Null()),
					},
				},
			},
			{ConfigDirectory: config.TestNameDirectory(), ConfigVariables: addField, ConfigPlanChecks: updateWithActivation},
			{ConfigDirectory: config.TestNameDirectory(), ConfigVariables: addAnotherField, ConfigPlanChecks: updateWithActivation},
		},
	})
}

func TestAccEditorInterfaceResourceUpdateWithContentTypeMultipleSpaceEnvironments(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("space-a", "environment-a")
	server.RegisterSpaceEnvironment("space-a", "environment-b")
	server.RegisterSpaceEnvironment("space-b", "environment-a")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"content_type_id": config.StringVariable(contentTypeID),
	}

	addField := maps.Clone(configVariables)
	addField["content_type_additional_fields"] = config.ListVariable(config.StringVariable("a"))
	addAnotherField := maps.Clone(configVariables)
	addAnotherField["content_type_additional_fields"] = config.ListVariable(config.StringVariable("a"), config.StringVariable("b"))

	updateWithActivation := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("contentful_content_type.test_a_a", plancheck.ResourceActionUpdate),
		plancheck.ExpectResourceAction("contentful_editor_interface.test_a_a", plancheck.ResourceActionUpdate),
		plancheck.ExpectResourceAction("contentful_content_type.test_a_b", plancheck.ResourceActionUpdate),
		plancheck.ExpectResourceAction("contentful_editor_interface.test_a_b", plancheck.ResourceActionUpdate),
		plancheck.ExpectResourceAction("contentful_content_type.test_b_a", plancheck.ResourceActionUpdate),
		plancheck.ExpectResourceAction("contentful_editor_interface.test_b_a", plancheck.ResourceActionUpdate),
	}}

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{ConfigDirectory: config.TestNameDirectory(), ConfigVariables: configVariables},
			{ConfigDirectory: config.TestNameDirectory(), ConfigVariables: addField, ConfigPlanChecks: updateWithActivation},
			{ConfigDirectory: config.TestNameDirectory(), ConfigVariables: addAnotherField, ConfigPlanChecks: updateWithActivation},
		},
	})
}
