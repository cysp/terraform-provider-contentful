# Terraform 1.17.3 imported this synthetic state with cysp/contentful v0.3.4.
# To recapture, pin "= 0.3.4" in a fresh copy and run terraform init.
# Set CONTENTFUL_URL and CONTENTFUL_MANAGEMENT_ACCESS_TOKEN for the local mock.
# Seed the local CMA server as in TestAccEditorInterfaceResourceEditors.
# Run terraform import contentful_editor_interface.test space/master/article.
terraform {
  required_providers {
    contentful = {
      source = "cysp/contentful"
    }
  }
}

resource "contentful_editor_interface" "test" {
  space_id        = "space"
  environment_id  = "master"
  content_type_id = "article"
  controls        = [{ field_id = "title" }]
}
