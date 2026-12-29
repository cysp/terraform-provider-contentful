package provider_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	errInvalidExpectedJSON = errors.New("invalid expected JSON")
	errInvalidActualJSON   = errors.New("invalid actual JSON")
	errJSONNotEqual        = errors.New("JSON values are not equal")
)

func TestAccEntryResourceImport(t *testing.T) {
	t.Parallel()

	const spaceID = "0p38pssr0fi3"

	server := newTestCMAServer(t)
	targetID := server.RegisterMasterEnvironmentAlias(spaceID)

	configVariables := config.Variables{
		"space_id":       config.StringVariable(spaceID),
		"environment_id": config.StringVariable("test"),
		"entry_id":       config.StringVariable("entry"),
	}

	server.SetEnvironmentAlias(cmt.NewEnvironmentAliasFromEnvironmentAliasData(spaceID, "test", cm.EnvironmentAliasData{
		Environment: cm.NewEnvironmentLink(targetID),
	}))
	server.SetEntry(spaceID, targetID, "test", "entry", cm.EntryRequest{
		Fields: cm.NewOptEntryFields(cm.EntryFields{"foo": []byte(testJSON("bar"))}),
		Metadata: cm.NewOptEntryMetadata(cm.EntryMetadata{
			Concepts: []cm.TaxonomyConceptLink{},
			Tags:     []cm.TagLink{},
		}),
	})

	version := getTestEntryForIDs(t, server, spaceID, targetID, "entry").Sys.Version
	require.Positive(t, version)

	counter := &entryImportMutationCounter{handler: server}

	importConfig := config.StaticDirectory("testdata/entry_resource/import")

	testAccMockedResource(t, counter, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    importConfig,
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory: importConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_entry.test",
				ImportState:     true,
				ImportStateId:   "a",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: importConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_entry.test",
				ImportState:     true,
				ImportStateId:   "a/b",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: importConfig,
				ConfigVariables: configVariables,
				ResourceName:    "contentful_entry.test",
				ImportState:     true,
				ImportStateId:   "a/b/c/d",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory:    importConfig,
				ConfigVariables:    configVariables,
				ResourceName:       "contentful_entry.test",
				ImportState:        true,
				ImportStateId:      "0p38pssr0fi3/test/entry",
				ImportStatePersist: true,
				ImportStateCheck: testAccImportAttributes(map[string]string{
					"id":             "0p38pssr0fi3/test/entry",
					"environment_id": "test",
				}),
			},
			{
				ConfigDirectory: importConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
				}},
				Check: func(*terraform.State) error {
					assert.Zero(t, counter.mutations.Load(), "import and refresh must only read the Entry")
					entry := getTestEntryForIDs(t, server, spaceID, targetID, "entry")
					require.Equal(t, version, entry.Sys.Version)
					require.False(t, entry.Sys.PublishedVersion.IsSet())

					return nil
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccEntryResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
		"entry_id":       config.StringVariable("nonexistent"),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/entry_resource/import"),
				ConfigVariables: configVariables,
				ResourceName:    "contentful_entry.test",
				ImportState:     true,
				ImportStateId:   "0p38pssr0fi3/test/nonexistent",
				ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

//nolint:paralleltest
func TestAccEntryResourceCreateWithID(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	entryID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"entry_id":        config.StringVariable(entryID),
		"content_type_id": config.StringVariable("author"),
		"fields": config.MapVariable(map[string]config.Variable{
			"name": config.StringVariable(testJSON(map[string]any{"en-AU": "name"})),
		}),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("id"), knownvalue.StringExact("0p38pssr0fi3/test/"+entryID)),
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccEntryResourceUpdate(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	configVariables1 := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("author"),
		"entry_fields": config.MapVariable(map[string]config.Variable{
			"name":  config.StringVariable(testJSON(map[string]any{"en-AU": "name"})),
			"blurb": config.StringVariable(testJSON(map[string]any{"en-AU": map[string]any{"nodeType": "document", "data": map[string]any{}, "content": []any{}}})),
		}),
	}

	configVariables2 := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("author"),
		"entry_fields": config.MapVariable(map[string]config.Variable{
			"name":  config.StringVariable(testJSON(map[string]any{"en-AU": "name (updated)"})),
			"blurb": config.StringVariable(testJSON(map[string]any{"en-AU": map[string]any{"nodeType": "document", "data": map[string]any{}, "content": []any{}}})),
		}),
	}

	expectEntryFields := func(name string) plancheck.PlanCheck {
		return plancheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("fields"), knownvalue.MapExact(map[string]knownvalue.Check{
			"name": knownvalue.StringExact(name),
			"blurb": knownvalue.StringFunc(func(actual string) error {
				return checkJSONEqual(testJSON(map[string]any{"en-AU": map[string]any{"nodeType": "document", "data": map[string]any{}, "content": []any{}}}), actual)
			}),
		}))
	}

	singleConfig := config.StaticDirectory("testdata/entry_resource/single")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables1,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionCreate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("entry_id"), knownvalue.NotNull()),
						expectEntryFields(testJSON(map[string]any{"en-AU": "name"})),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("entry_id"), knownvalue.NotNull()),
						expectEntryFields(testJSON(map[string]any{"en-AU": "name"})),
					},
				},
			},
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables2,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue("contentful_entry.test", tfjsonpath.New("entry_id"), knownvalue.NotNull()),
						plancheck.ExpectUnknownValue("contentful_entry.test", tfjsonpath.New("published_version")),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						expectEntryFields(testJSON(map[string]any{"en-AU": "name (updated)"})),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						expectEntryFields(testJSON(map[string]any{"en-AU": "name (updated)"})),
					},
				},
			},
		},
	})
}

func TestAccEntryResourceRejectsOmittedNonemptyMutationFields(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t, cmt.WithOmittedEntryMutationResponseFields())
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	testAccMockedResource(t, server, resource.TestCase{Steps: []resource.TestStep{{
		Config: `
resource "contentful_entry" "test" {
  space_id        = "0p38pssr0fi3"
  environment_id  = "test"
  content_type_id = "author"
  fields = {
    name = jsonencode({ "en-AU" = "name" })
  }
}
`,
		ExpectError: regexp.MustCompile(`Unexpected entry fields`),
	}}})
}

//nolint:paralleltest
func TestAccEntryResourceDeleted(t *testing.T) {
	parallelWhenMocked(t)

	singleConfig := config.StaticDirectory("testdata/entry_resource/single")
	duplicateConfig := config.StaticDirectory("testdata/entry_resource/import_duplicate")
	emptyConfig := config.StaticDirectory("testdata/entry_resource/empty")

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	configVariables := config.Variables{
		"space_id":        config.StringVariable("0p38pssr0fi3"),
		"environment_id":  config.StringVariable("test"),
		"content_type_id": config.StringVariable("author"),
		"entry_fields": config.MapVariable(map[string]config.Variable{
			"name": config.StringVariable(testJSON(map[string]any{"en-AU": "name"})),
		}),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory: duplicateConfig,
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory: emptyConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionDestroy),
						plancheck.ExpectResourceAction("contentful_entry.test_dup", plancheck.ResourceActionDestroy),
					},
				},
			},
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ConfigDirectory: duplicateConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("contentful_entry.test_dup", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("contentful_entry.test_dup", plancheck.ResourceActionDestroy),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionCreate),
					},
				},
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionCreate),
					},
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ConfigDirectory: emptyConfig,
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_entry.test", plancheck.ResourceActionDestroy),
					},
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccEntryResourceMissingFields(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	testID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
		"test_id":        config.StringVariable(testID),
	}

	withSymbol := maps.Clone(configVariables)
	withSymbol["entry_fields"] = config.MapVariable(map[string]config.Variable{
		"b": config.StringVariable(testJSON(map[string]any{"en-AU": "b"})),
	})

	withEmptyArray := maps.Clone(configVariables)
	withEmptyArray["entry_fields"] = config.MapVariable(map[string]config.Variable{
		"c": config.StringVariable(testJSON(map[string]any{"en-AU": []any{}})),
	})

	step := entryLifecycleStep(tfjsonpath.New("fields"))
	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			step(configVariables, plancheck.ResourceActionCreate, knownvalue.MapExact(map[string]knownvalue.Check{})),
			step(withSymbol, plancheck.ResourceActionUpdate, knownvalue.MapExact(map[string]knownvalue.Check{
				"b": knownvalue.StringExact(testJSON(map[string]any{"en-AU": "b"})),
			})),
			step(withEmptyArray, plancheck.ResourceActionUpdate, knownvalue.MapExact(map[string]knownvalue.Check{
				"c": knownvalue.StringExact(testJSON(map[string]any{"en-AU": []any{}})),
			})),
		},
	})
}

func checkJSONEqual(expected string, actual string) error {
	var expectedJSON any

	err := json.Unmarshal([]byte(expected), &expectedJSON)
	if err != nil {
		return fmt.Errorf("%w: %w", errInvalidExpectedJSON, err)
	}

	var actualJSON any

	err = json.Unmarshal([]byte(actual), &actualJSON)
	if err != nil {
		return fmt.Errorf("%w: %w", errInvalidActualJSON, err)
	}

	if !reflect.DeepEqual(expectedJSON, actualJSON) {
		return fmt.Errorf("%w: expected %s, got %s", errJSONNotEqual, expected, actual)
	}

	return nil
}

func TestAccEntryResourceMetadataConcepts(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	testAccMockedResource(t, server, resource.TestCase{Steps: entryMetadataSteps("entry_concepts", "concepts")})
}

//nolint:paralleltest
func TestAccEntryResourceMetadataTags(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	testAccMockableResource(t, server, resource.TestCase{Steps: entryMetadataSteps("entry_tags", "tags")})
}

func entryMetadataSteps(variable, attribute string) []resource.TestStep {
	defaults := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
		"test_id":        config.StringVariable("acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")),
	}

	initial := maps.Clone(defaults)
	initial[variable] = config.ListVariable(config.StringVariable("testAbc"))

	updated := maps.Clone(defaults)
	updated[variable] = config.ListVariable(config.StringVariable("testDef"), config.StringVariable("testGhi"))

	cleared := maps.Clone(defaults)
	cleared[variable] = config.ListVariable()

	step := entryLifecycleStep(tfjsonpath.New("metadata").AtMapKey(attribute))

	return []resource.TestStep{
		step(initial, plancheck.ResourceActionCreate, knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("testAbc")})),
		step(updated, plancheck.ResourceActionUpdate, knownvalue.ListExact([]knownvalue.Check{
			knownvalue.StringExact("testDef"), knownvalue.StringExact("testGhi"),
		})),
		step(cleared, plancheck.ResourceActionUpdate, knownvalue.ListSizeExact(0)),
		step(defaults, plancheck.ResourceActionNoop, knownvalue.ListSizeExact(0)),
	}
}

func entryLifecycleStep(path tfjsonpath.Path) func(config.Variables, plancheck.ResourceActionType, knownvalue.Check) resource.TestStep {
	const address = "contentful_entry.test"

	identity := statecheck.CompareValue(compare.ValuesSame())

	return func(variables config.Variables, action plancheck.ResourceActionType, want knownvalue.Check) resource.TestStep {
		return resource.TestStep{
			ConfigDirectory: config.TestNameDirectory(),
			ConfigVariables: variables,
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, action)},
				PostApplyPostRefresh: []plancheck.PlanCheck{expectPriorValue(address, path, want)},
			},
			ConfigStateChecks: []statecheck.StateCheck{
				identity.AddStateValue(address, tfjsonpath.New("entry_id")),
			},
		}
	}
}
