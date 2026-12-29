package provider_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
)

//nolint:paralleltest
func TestAccContentTypeResourceImport(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
	}

	server.SetContentType("0p38pssr0fi3", "test", "author", cm.ContentTypeRequestData{
		Name:   "Author",
		Fields: []cm.ContentTypeField{},
	})

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    config.TestNameDirectory(),
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ResourceName:    "contentful_content_type.author",
				ImportState:     true,
				ImportStateId:   "a",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ResourceName:    "contentful_content_type.author",
				ImportState:     true,
				ImportStateId:   "a/b",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: configVariables,
				ResourceName:    "contentful_content_type.author",
				ImportState:     true,
				ImportStateId:   "a/b/c/d",
				ExpectError:     regexp.MustCompile(`Invalid import ID`),
			},
			{
				ConfigDirectory:  config.TestNameDirectory(),
				ConfigVariables:  configVariables,
				ResourceName:     "contentful_content_type.author",
				ImportState:      true,
				ImportStateId:    "0p38pssr0fi3/test/author",
				ImportStateCheck: testAccImportAttributes(map[string]string{"id": "0p38pssr0fi3/test/author", "space_id": "0p38pssr0fi3", "environment_id": "test", "content_type_id": "author"}),
			},
		},
	})
}

func TestAccContentTypeResourceImportWithTaxonomy(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.SetContentType("0p38pssr0fi3", "test", "author", cm.ContentTypeRequestData{
		Name:         "Author",
		Description:  cm.NewOptNilString("An author"),
		DisplayField: "name",
		Fields:       []cm.ContentTypeField{},
		Metadata: cm.NewOptContentTypeMetadata(cm.ContentTypeMetadata{
			Taxonomy: []cm.ContentTypeMetadataTaxonomyItem{
				{
					Sys: cm.ContentTypeMetadataTaxonomyItemSys{
						Type:     cm.ContentTypeMetadataTaxonomyItemSysTypeLink,
						ID:       "furniture",
						LinkType: cm.ContentTypeMetadataTaxonomyItemSysLinkTypeTaxonomyConceptScheme,
					},
				},
				{
					Sys: cm.ContentTypeMetadataTaxonomyItemSys{
						Type:     cm.ContentTypeMetadataTaxonomyItemSysTypeLink,
						ID:       "livingRoomFurniture",
						LinkType: cm.ContentTypeMetadataTaxonomyItemSysLinkTypeTaxonomyConcept,
					},
				},
			},
		}),
	})
	handler := &contentTypeActivationTestHandler{delegate: server}

	configVariables := config.Variables{
		"space_id":       config.StringVariable("0p38pssr0fi3"),
		"environment_id": config.StringVariable("test"),
	}

	testAccMockedResource(t, handler, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory:    config.StaticDirectory("testdata/TestAccContentTypeResourceImport"),
				ConfigVariables:    configVariables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				ConfigDirectory:    config.StaticDirectory("testdata/TestAccContentTypeResourceImport"),
				ConfigVariables:    configVariables,
				ResourceName:       "contentful_content_type.author",
				ImportState:        true,
				ImportStateId:      "0p38pssr0fi3/test/author",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					check := testAccImportAttributes(map[string]string{
						"id":                  "0p38pssr0fi3/test/author",
						"metadata.taxonomy.#": "2",
						"metadata.taxonomy.0.taxonomy_concept_scheme.id": "furniture",
						"metadata.taxonomy.1.taxonomy_concept.id":        "livingRoomFurniture",
					})

					err := check(states)
					if err != nil {
						return err
					}

					if value, exists := states[0].Attributes["published_version"]; exists {
						return fmt.Errorf("%w: imported published_version is %q, want null", errUnexpectedImportedState, value)
					}

					return nil
				},
			},
			{
				PreConfig: func() {
					handler.resetRequestHistory()
				},
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceImport"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.author", plancheck.ResourceActionNoop),
						plancheck.ExpectKnownValue(
							"contentful_content_type.author",
							tfjsonpath.New("published_version"),
							knownvalue.Null(),
						),
					},
				},
				ConfigStateChecks: append(
					contentTypeTaxonomyStateChecks("contentful_content_type.author"),
					statecheck.ExpectKnownValue(
						"contentful_content_type.author",
						tfjsonpath.New("published_version"),
						knownvalue.Null(),
					),
				),
				Check: contentTypeActivationRequestCheck(handler, 0, 0),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceImport"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.author", plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccContentTypeResourceCreateNotFoundEnvironment(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")
	handler := &contentTypeActivationTestHandler{delegate: server}

	environmentID := "acctest-missing-" + acctest.RandStringFromCharSet(12, "abcdefghijklmnopqrstuvwxyz")
	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	expectError := regexp.MustCompile(`(?s)Failed to create content type.*Error: NotFound\b`)

	mocked := os.Getenv("TF_ACC_MOCKED") != ""
	if mocked {
		expectError = regexp.MustCompile(`(?s)Failed to create content type.*Error: NotFound: Environment not found`)
	}

	testAccMockableResource(t, handler, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/content_type_draft"),
				ConfigVariables: config.Variables{
					"space_id":             config.StringVariable("0p38pssr0fi3"),
					"environment_id":       config.StringVariable(environmentID),
					"test_content_type_id": config.StringVariable(contentTypeID),
				},
				ExpectError: expectError,
			},
		},
	})

	if mocked {
		require.Equal(t, []contentTypeEvent{{
			Operation: contentTypeOperationPut,
			Method:    http.MethodPut,
			Path:      "/spaces/0p38pssr0fi3/environments/" + environmentID + "/content_types/" + contentTypeID,
			Version:   -1,
		}}, handler.eventHistory())
		require.JSONEq(t, expectedContentTypeDraftJSON(contentTypeID), string(handler.lastPutBody()))
	}
}

//nolint:paralleltest
func TestAccContentTypeResourceCreate(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/content_type_draft"),
				ConfigVariables: configVariables,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(1),
					),
				},
			},
		},
	})
}

const (
	contentTypeValidatedFieldsDir = "testdata/content_type_with_editor_interface/validated_fields"
	contentTypeNameOnlyDir        = "testdata/content_type_with_editor_interface/name_only"
	contentTypeWithSlugDir        = "testdata/content_type_with_editor_interface/with_slug"
)

//nolint:paralleltest
func TestAccContentTypeResourceUpdate(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory(contentTypeNameOnlyDir),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory(contentTypeWithSlugDir),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue("contentful_content_type.test", tfjsonpath.New("published_version")),
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(3),
					),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory(contentTypeWithSlugDir),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory(contentTypeValidatedFieldsDir),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue("contentful_content_type.test", tfjsonpath.New("published_version")),
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(5),
					),
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccContentTypeResourceRemovePublishedField(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceRemovePublishedField/1"),
				ConfigVariables: configVariables,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(1),
					),
				},
				Check: contentTypeMockRemoteVersionCheck(t.Context(), server, contentTypeID, 2, 1),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceRemovePublishedField/3"),
				ConfigVariables: configVariables,
				ExpectError: regexp.MustCompile(
					`You need to omit a field before deleting it`,
				),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceRemovePublishedField/1"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("fields"),
						knownvalue.ListSizeExact(2),
					),
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("fields").AtSliceIndex(1).AtMapKey("id"),
						knownvalue.StringExact("obsolete"),
					),
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("fields").AtSliceIndex(1).AtMapKey("omitted"),
						knownvalue.Bool(false),
					),
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(1),
					),
				},
				Check: contentTypeMockRemoteVersionCheck(t.Context(), server, contentTypeID, 2, 1),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceRemovePublishedField/2"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue("contentful_content_type.test", tfjsonpath.New("published_version")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("fields").AtSliceIndex(1).AtMapKey("omitted"),
						knownvalue.Bool(true),
					),
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(3),
					),
				},
				Check: contentTypeMockRemoteVersionCheck(t.Context(), server, contentTypeID, 4, 3),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceRemovePublishedField/3"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue("contentful_content_type.test", tfjsonpath.New("published_version")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("fields"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(5),
					),
				},
				Check: contentTypeMockRemoteVersionCheck(t.Context(), server, contentTypeID, 6, 5),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceRemovePublishedField/3"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
					},
				},
				Check: contentTypeMockRemoteVersionCheck(t.Context(), server, contentTypeID, 6, 5),
			},
		},
	})
}

var errUnexpectedContentTypeVersion = errors.New("unexpected content type version")

func contentTypeMockRemoteVersionCheck(
	ctx context.Context,
	server *cmt.Server,
	contentTypeID string,
	wantVersion int,
	wantPublishedVersion int,
) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if os.Getenv("TF_ACC_MOCKED") == "" {
			return nil
		}

		response, err := server.Handler().GetContentType(ctx, cm.GetContentTypeParams{
			SpaceID: "0p38pssr0fi3", EnvironmentID: "test", ContentTypeID: contentTypeID,
		})
		if err != nil {
			return fmt.Errorf("get mocked content type: %w", err)
		}

		contentType, ok := response.(*cm.ContentType)
		if !ok {
			return fmt.Errorf("%w: got response %T", errUnexpectedContentTypeVersion, response)
		}

		publishedVersion, published := contentType.Sys.PublishedVersion.Get()
		if contentType.Sys.Version != wantVersion || !published || publishedVersion != wantPublishedVersion {
			return fmt.Errorf(
				"%w: got version=%d publishedVersion=%d published=%t, want version=%d publishedVersion=%d published=true",
				errUnexpectedContentTypeVersion,
				contentType.Sys.Version,
				publishedVersion,
				published,
				wantVersion,
				wantPublishedVersion,
			)
		}

		return nil
	}
}

//nolint:paralleltest
func TestAccContentTypeResourceUpdateMetadata(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/annotations_only"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: contentTypeTaxonomyStateChecks("contentful_content_type.test"),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/1"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: contentTypeMetadataWithoutAnnotationsStateChecks(),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/1"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: contentTypeMetadataWithoutAnnotationsStateChecks(),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/3"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/3"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func contentTypeTaxonomyStateChecks(resourceAddress string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue(
			resourceAddress,
			tfjsonpath.New("metadata").AtMapKey("taxonomy").AtSliceIndex(0).AtMapKey("taxonomy_concept_scheme").AtMapKey("id"),
			knownvalue.StringExact("furniture"),
		),
		statecheck.ExpectKnownValue(
			resourceAddress,
			tfjsonpath.New("metadata").AtMapKey("taxonomy").AtSliceIndex(1).AtMapKey("taxonomy_concept").AtMapKey("id"),
			knownvalue.StringExact("livingRoomFurniture"),
		),
	}
}

func contentTypeMetadataWithoutAnnotationsStateChecks() []statecheck.StateCheck {
	return append(contentTypeTaxonomyStateChecks("contentful_content_type.test"), statecheck.ExpectKnownValue(
		"contentful_content_type.test",
		tfjsonpath.New("metadata").AtMapKey("annotations"),
		knownvalue.Null(),
	))
}

func TestAccContentTypeResourceTaxonomyDrift(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")
	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/1"),
				ConfigVariables: configVariables,
			},
			{
				PreConfig: func() {
					setContentTypeTaxonomyDrift(t, server, contentTypeID, []cm.ContentTypeMetadataTaxonomyItem{
						contentTypeTaxonomyConceptScheme("furniture"),
					})
				},
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/1"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
						plancheck.ExpectKnownValue(
							"contentful_content_type.test",
							tfjsonpath.New("published_version"),
							knownvalue.Int64Exact(1),
						),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("metadata").AtMapKey("taxonomy"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						"contentful_content_type.test",
						tfjsonpath.New("published_version"),
						knownvalue.Int64Exact(1),
					),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/2"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: contentTypeTaxonomyStateChecks("contentful_content_type.test"),
			},
			{
				PreConfig: func() {
					setContentTypeTaxonomyDrift(t, server, contentTypeID, []cm.ContentTypeMetadataTaxonomyItem{})
				},
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/2"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: contentTypeTaxonomyStateChecks("contentful_content_type.test"),
			},
		},
	})
}

func setContentTypeTaxonomyDrift(
	t *testing.T,
	server *cmt.Server,
	contentTypeID string,
	taxonomy []cm.ContentTypeMetadataTaxonomyItem,
) {
	t.Helper()

	response, err := server.Handler().GetContentType(t.Context(), cm.GetContentTypeParams{
		SpaceID: "0p38pssr0fi3", EnvironmentID: "test", ContentTypeID: contentTypeID,
	})
	require.NoError(t, err)

	contentType, ok := response.(*cm.ContentType)
	require.True(t, ok)

	metadata := contentType.Metadata.Or(cm.ContentTypeMetadata{})
	metadata.Taxonomy = taxonomy
	contentType.Metadata.SetTo(metadata)
	contentType.Sys.Version++
	server.SetContentTypeResponse(*contentType)
}

func contentTypeTaxonomyConceptScheme(id string) cm.ContentTypeMetadataTaxonomyItem {
	return cm.ContentTypeMetadataTaxonomyItem{
		Sys: cm.ContentTypeMetadataTaxonomyItemSys{
			Type:     cm.ContentTypeMetadataTaxonomyItemSysTypeLink,
			ID:       id,
			LinkType: cm.ContentTypeMetadataTaxonomyItemSysLinkTypeTaxonomyConceptScheme,
		},
	}
}

//nolint:paralleltest
func TestAccContentTypeResourceRemoveAnnotationsMetadata(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/annotations_only"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_content_type.test", tfjsonpath.New("metadata").AtMapKey("annotations"), knownvalue.NotNull()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/1"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_content_type.test", tfjsonpath.New("metadata"), knownvalue.Null()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/TestAccContentTypeResourceUpdateMetadata/1"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccContentTypeResourceUpdateResourceLinks(t *testing.T) {
	t.Parallel()

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	testAccMockedResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory(contentTypeNameOnlyDir),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/content_type_with_editor_interface/resource_links"),
				ConfigVariables: configVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("contentful_editor_interface.test", plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("contentful_content_type.test", tfjsonpath.New("fields").AtSliceIndex(3).AtMapKey("allowed_resources"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"external":         knownvalue.ObjectExact(map[string]knownvalue.Check{"type": knownvalue.StringExact("external-resource-type")}),
							"contentful_entry": knownvalue.Null(),
						}),
					})),
					statecheck.ExpectKnownValue("contentful_content_type.test", tfjsonpath.New("fields").AtSliceIndex(4).AtMapKey("allowed_resources"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"external": knownvalue.Null(),
							"contentful_entry": knownvalue.ObjectExact(map[string]knownvalue.Check{
								"source": knownvalue.StringExact("cross-space"),
								"content_types": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("cross-space-content-type-abc"), knownvalue.StringExact("cross-space-content-type-def"),
								}),
							}),
						}),
					})),
				},
			},
		},
	})
}

//nolint:paralleltest
func TestAccContentTypeResourceDeleted(t *testing.T) {
	parallelWhenMocked(t)

	server := newTestCMAServer(t)

	server.RegisterSpaceEnvironment("0p38pssr0fi3", "test")

	contentTypeID := "acctest_" + acctest.RandStringFromCharSet(8, "abcdefghijklmnopqrstuvwxyz")

	configVariables := config.Variables{
		"space_id":             config.StringVariable("0p38pssr0fi3"),
		"environment_id":       config.StringVariable("test"),
		"test_content_type_id": config.StringVariable(contentTypeID),
	}

	singleConfig := config.StaticDirectory("testdata/TestAccContentTypeResourceDeleted/1")

	testAccMockableResource(t, server, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ConfigDirectory: singleConfig,
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory: config.TestStepDirectory(),
				ConfigVariables: configVariables,
			},
			{
				ConfigDirectory:    singleConfig,
				ConfigVariables:    configVariables,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}
