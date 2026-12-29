package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Exercise the endpoint's own response through Terraform. The protocol tests
// supply a well-formed 404 and check the exact request, diagnostics and state.
//
//nolint:paralleltest
func TestAccResourceImportNotFound(t *testing.T) {
	parallelWhenMocked(t)

	const (
		organizationID = "2zuSjSO4A0e6GKBrhJRe2m"
		spaceID        = "0p38pssr0fi3"
	)

	for _, test := range []struct {
		address   string
		directory string
		variables config.Variables
		importID  string
	}{
		{
			address:   "contentful_app_definition.test",
			directory: "testdata/app_definition_resource/import",
			variables: config.Variables{"organization_id": config.StringVariable(organizationID)},
			importID:  organizationID + "/nonexistent",
		},
		{
			address:   "contentful_editor_interface.test",
			directory: "testdata/editor_interface_resource/minimal",
			variables: config.Variables{
				"space_id":        config.StringVariable(spaceID),
				"environment_id":  config.StringVariable("test"),
				"content_type_id": config.StringVariable("nonexistent"),
			},
			importID: spaceID + "/test/nonexistent",
		},
		{
			address:   "contentful_role.test",
			directory: "testdata/role_resource/minimal",
			variables: config.Variables{"space_id": config.StringVariable(spaceID)},
			importID:  spaceID + "/nonexistent",
		},
		{
			// A real Space has default enablements. The missing Space must not.
			address:   "contentful_space_enablements.test",
			directory: "testdata/space_enablements_resource/minimal",
			variables: config.Variables{"space_id": config.StringVariable(spaceID)},
			importID:  "nonexistent",
		},
		{
			address:   "contentful_tag.test",
			directory: "testdata/tag_resource",
			variables: config.Variables{
				"space_id":       config.StringVariable(spaceID),
				"environment_id": config.StringVariable("test"),
				"tag_id":         config.StringVariable("nonexistent"),
				"name":           config.StringVariable("Missing"),
				"visibility":     config.StringVariable("private"),
			},
			importID: spaceID + "/test/nonexistent",
		},
		{
			address:   "contentful_webhook.test",
			directory: "testdata/webhook_resource/import",
			variables: config.Variables{"space_id": config.StringVariable(spaceID)},
			importID:  spaceID + "/nonexistent",
		},
	} {
		t.Run(test.address, func(t *testing.T) {
			parallelWhenMocked(t)

			server := newTestCMAServer(t)
			server.RegisterSpaceEnvironment(spaceID, "master")
			server.RegisterSpaceEnvironment(spaceID, "test")

			testAccMockableResource(t, server, resource.TestCase{Steps: []resource.TestStep{{
				ConfigDirectory: config.StaticDirectory(test.directory),
				ConfigVariables: test.variables,
				ResourceName:    test.address,
				ImportState:     true,
				ImportStateId:   test.importID,
				ExpectError:     regexp.MustCompile(`Cannot import non-existent remote object`),
			}}})
		})
	}
}
