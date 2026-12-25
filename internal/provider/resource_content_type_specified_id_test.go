package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

const (
	contentTypeTestPutPath      = "/spaces/space/environments/environment/content_types/content-type"
	contentTypeTestActivatePath = contentTypeTestPutPath + "/published"
)

type contentTypeCollisionObservationAdapter struct {
	*contentTypeActivationTestHandler
}

// ServeHTTP turns an unsafe successful collision into the rejection the
// provider should have received. Delegating first makes the old version-fenced
// Create observable through the independent fake store: it overwrites the
// sentinel before Terraform sees the conflict, while create-only leaves it
// unchanged.
func (h *contentTypeCollisionObservationAdapter) ServeHTTP(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPut || request.URL.Path != contentTypeTestPutPath {
		h.contentTypeActivationTestHandler.ServeHTTP(responseWriter, request)

		return
	}

	recorder := httptest.NewRecorder()
	h.contentTypeActivationTestHandler.ServeHTTP(recorder, request)

	if recorder.Code >= http.StatusOK && recorder.Code < http.StatusMultipleChoices {
		message := "Version mismatch"
		h.recordError(cmt.WriteContentfulManagementErrorResponse(
			responseWriter, http.StatusConflict, string(cm.ErrorSysIDVersionMismatch), &message, nil,
		))

		return
	}

	h.writeResponse(responseWriter, recorder, recorder.Body.Bytes())
}

func TestAccContentTypeResourceSpecifiedIDCreateUsesCreateOnlyRequest(t *testing.T) {
	t.Parallel()

	server, recorder := newContentTypeSpecifiedIDFixture(t)

	testAccMockedResource(t, recorder, resource.TestCase{Steps: []resource.TestStep{
		{
			Config: managedContentTypeConfig("Created"),
			Check: func(*terraform.State) error {
				require.NoError(t, recorder.handlerError())

				requests := recorder.rawRequestHistory()
				require.Len(t, requests, 2, "expected one Content Type draft PUT followed by one activation")

				draft, activation := requests[0], requests[1]
				require.Equal(t, http.MethodPut, draft.Method)
				require.Equal(t, contentTypeTestPutPath, draft.Path)
				require.Empty(t, draft.VersionValues, "specified-ID Create must omit X-Contentful-Version")
				require.JSONEq(t, testJSON(map[string]any{
					"name":         "Created",
					"description":  "Managed Content Type",
					"displayField": "title",
					"fields": []any{
						map[string]any{
							"id":          "title",
							"name":        "Title",
							"type":        "Symbol",
							"localized":   false,
							"disabled":    false,
							"omitted":     false,
							"required":    true,
							"validations": []any{},
						},
					},
				}), string(draft.Body))

				require.Equal(t, http.MethodPut, activation.Method)
				require.Equal(t, contentTypeTestActivatePath, activation.Path)
				require.Empty(t, activation.Body)
				require.Equal(t, []string{"1"}, activation.VersionValues, "Create must activate the exact version returned by the draft PUT")

				contentType := getSpecifiedIDContentType(t, server)
				require.Equal(t, 2, contentType.Sys.Version)
				require.Equal(t, 1, contentType.Sys.PublishedVersion.Or(0))
				require.Equal(t, "Created", contentType.Name)

				return nil
			},
		},
		{
			PreConfig: recorder.resetRequestHistory,
			Config:    managedContentTypeConfig("Created"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionNoop),
			}},
			Check: func(*terraform.State) error {
				require.NoError(t, recorder.handlerError())
				require.Empty(t, recorder.rawRequestHistory(), "a stable refresh and plan must not mutate the Content Type")

				return nil
			},
		},
	}})
}

func TestAccContentTypeResourceSpecifiedIDCollisionDoesNotMutateActivateOrAdopt(t *testing.T) {
	t.Parallel()

	server, recorder := newContentTypeSpecifiedIDFixture(t)
	server.SetContentType("space", "environment", "content-type", cm.ContentTypeRequestData{
		Name:         "Sentinel",
		Description:  cm.NewOptNilString("Must survive"),
		DisplayField: "sentinel",
		Fields: []cm.ContentTypeRequestDataFieldsItem{{
			ID: "sentinel", Name: "Sentinel", Type: "Symbol",
			Localized: cm.NewOptBool(false), Required: cm.NewOptBool(true),
			Disabled: cm.NewOptBool(false), Omitted: cm.NewOptBool(false),
		}},
	})
	beforeCollision := snapshotSpecifiedIDContentType(t, server)

	adapter := &contentTypeCollisionObservationAdapter{recorder}

	testAccMockedResource(t, adapter, resource.TestCase{Steps: []resource.TestStep{
		{
			Config:      managedContentTypeConfig("Must not replace sentinel"),
			ExpectError: regexp.MustCompile(`(?s)Failed to create content type.*VersionMismatch.*version precondition was not\s+satisfied`),
		},
		{
			PreConfig: func() {
				require.NoError(t, recorder.handlerError())

				contentType := getSpecifiedIDContentType(t, server)
				require.JSONEq(t, string(beforeCollision), string(snapshotSpecifiedIDContentType(t, server)), "collision must preserve the complete remote Content Type")
				require.Equal(t, 1, contentType.Sys.Version, "collision must not advance the sentinel version")
				require.False(t, contentType.Sys.PublishedVersion.IsSet(), "collision must not activate the sentinel")
				require.Equal(t, "Sentinel", contentType.Name)
				require.Equal(t, "Must survive", contentType.Description.Or(""))
				require.Equal(t, "sentinel", contentType.DisplayField.Or(""))
				require.Len(t, contentType.Fields, 1)
				require.Equal(t, "sentinel", contentType.Fields[0].ID)

				requests := recorder.rawRequestHistory()
				require.Len(t, requests, 1, "collision must not be followed by activation")
				require.Equal(t, http.MethodPut, requests[0].Method)
				require.Equal(t, contentTypeTestPutPath, requests[0].Path)
				require.Empty(t, requests[0].VersionValues, "collision request must be create-only")
			},
			Config:      managedContentTypeConfig("Must not replace sentinel"),
			ExpectError: regexp.MustCompile(`(?s)Failed to create content type.*VersionMismatch.*version precondition was not\s+satisfied`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction("contentful_content_type.test", plancheck.ResourceActionCreate),
			}},
		},
	}})

	requests := recorder.rawRequestHistory()
	require.Len(t, requests, 2)
	require.Equal(t, requests[0], requests[1], "both create attempts must be identical")
	require.JSONEq(t, string(beforeCollision), string(snapshotSpecifiedIDContentType(t, server)))
}

func newContentTypeSpecifiedIDFixture(t *testing.T) (*cmt.Server, *contentTypeActivationTestHandler) {
	t.Helper()

	server := newTestCMAServer(t)
	server.RegisterSpaceEnvironment("space", "environment")

	return server, &contentTypeActivationTestHandler{delegate: server}
}

func managedContentTypeConfig(name string) string {
	return fmt.Sprintf(`
resource "contentful_content_type" "test" {
  space_id        = "space"
  environment_id  = "environment"
  content_type_id = "content-type"

  name          = %q
  description   = "Managed Content Type"
  display_field = "title"

  fields = [{
    id        = "title"
    name      = "Title"
    type      = "Symbol"
    localized = false
    required  = true
  }]
}
`, name)
}

func getSpecifiedIDContentType(t *testing.T, server *cmt.Server) *cm.ContentType {
	t.Helper()

	response, err := server.Handler().GetContentType(t.Context(), cm.GetContentTypeParams{
		SpaceID: "space", EnvironmentID: "environment", ContentTypeID: "content-type",
	})
	require.NoError(t, err)

	contentType, ok := response.(*cm.ContentType)
	require.True(t, ok)

	return contentType
}

func snapshotSpecifiedIDContentType(t *testing.T, server *cmt.Server) []byte {
	t.Helper()

	snapshot, err := json.Marshal(getSpecifiedIDContentType(t, server))
	require.NoError(t, err)

	return snapshot
}
