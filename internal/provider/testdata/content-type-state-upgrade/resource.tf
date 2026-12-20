# Terraform 1.17.3 imported this synthetic state with cysp/contentful v0.0.62.
# To recapture, pin "= 0.0.62" in a fresh copy and run terraform init.
# Set CONTENTFUL_URL and CONTENTFUL_MANAGEMENT_ACCESS_TOKEN for the local mock.
# Seed the local CMA server using seedContentTypeDraft with ID "draft".
# Run terraform import contentful_content_type.test space/environment/draft.
terraform {
  required_providers {
    contentful = {
      source = "cysp/contentful"
    }
  }
}

resource "contentful_content_type" "test" {
  space_id        = "space"
  environment_id  = "environment"
  content_type_id = "draft"

  name          = "Test"
  description   = "Test content type (draft)"
  display_field = "name"

  fields = [
    {
      id        = "name"
      name      = "Name"
      type      = "Symbol"
      required  = true
      localized = false
    },
    {
      id   = "flags"
      name = "Flags"
      type = "Array"
      items = {
        type = "Symbol"
      }
      required  = false
      localized = false
    },
  ]
}
