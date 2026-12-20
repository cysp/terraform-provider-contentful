# Terraform 1.17.3 imported this synthetic state with cysp/contentful v0.0.62.
# To recapture, pin "= 0.0.62" in a fresh copy and run terraform init.
# Set CONTENTFUL_URL and CONTENTFUL_MANAGEMENT_ACCESS_TOKEN for the local mock.
# Seed the local CMA server as in TestAccExtensionResourceLegacyStatePreservesSources.
# Import each contentful_extension.test[i] from space/environment/<id> in local.ids order.
terraform {
  required_providers {
    contentful = {
      source = "cysp/contentful"
    }
  }
}

locals {
  ids = ["src", "srcdoc", "empty-srcdoc"]
}

resource "contentful_extension" "test" {
  count          = length(local.ids)
  space_id       = "space"
  environment_id = "environment"
  extension_id   = local.ids[count.index]

  extension = {
    name        = local.ids[count.index]
    field_types = []
  }
}
