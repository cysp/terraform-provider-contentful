package provider_test

import (
	"testing"

	cm "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go"
	cmt "github.com/cysp/terraform-provider-contentful/internal/contentful-management-go/testing"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

//nolint:tparallel // The parent sets the provider namespace for both fixture runs.
func TestAccContentTypeResourceLegacyStateDoesNotAuthorizeActivation(t *testing.T) {
	t.Setenv(resource.EnvTfAccProviderNamespace, "cysp")
	testAccLegacyStateRefreshModes(t, func(t *testing.T, noRefresh bool) {
		t.Helper()

		server := newTestCMAServer(t)
		server.RegisterSpaceEnvironment("space", "environment")

		draft := seedContentTypeDraft(t, server, "draft")
		activated, err := server.Handler().ActivateContentType(t.Context(), cm.ActivateContentTypeParams{
			SpaceID: "space", EnvironmentID: "environment", ContentTypeID: "draft", XContentfulVersion: draft.Sys.Version,
		})
		require.NoError(t, err)
		require.IsType(t, &cm.ContentTypeStatusCode{}, activated)

		handler := &contentTypeActivationTestHandler{delegate: server}
		step := legacyPublicationStep("testdata/content-type-state-upgrade", "contentful_content_type.test", noRefresh)
		step.Check = contentTypeActivationRequestCheck(handler, 0, 0)

		testAccMockedResource(t, handler, resource.TestCase{
			AdditionalCLIOptions: &resource.AdditionalCLIOptions{Plan: resource.PlanOptions{NoRefresh: noRefresh}},
			Steps:                []resource.TestStep{step},
		})
	})
}

func seedContentTypeDraft(t *testing.T, server *cmt.Server, contentTypeID string) cm.ContentType {
	t.Helper()

	request := cm.ContentTypeRequestData{
		Name:         "Test",
		Description:  cm.NewOptNilString("Test content type (" + contentTypeID + ")"),
		DisplayField: "name",
		Fields: []cm.ContentTypeRequestDataFieldsItem{
			{
				ID: "name", Name: "Name", Type: "Symbol",
				Required: cm.NewOptBool(true), Localized: cm.NewOptBool(false),
				Disabled: cm.NewOptBool(false), Omitted: cm.NewOptBool(false),
			},
			{
				ID: "flags", Name: "Flags", Type: "Array",
				Items:    cm.NewOptContentTypeRequestDataFieldsItemItems(cm.ContentTypeRequestDataFieldsItemItems{Type: cm.NewOptString("Symbol")}),
				Required: cm.NewOptBool(false), Localized: cm.NewOptBool(false),
				Disabled: cm.NewOptBool(false), Omitted: cm.NewOptBool(false),
			},
		},
	}
	putResponse, err := server.Handler().PutContentType(t.Context(), &request, cm.PutContentTypeParams{
		SpaceID: "space", EnvironmentID: "environment", ContentTypeID: contentTypeID,
	})
	require.NoError(t, err)

	put, ok := putResponse.(*cm.ContentTypeStatusCode)
	require.True(t, ok)

	return put.Response
}
