# Terraform 1.17.2 wrote the adjacent terraform.tfstate. To reproduce it in a
# fresh directory, change fields to { managed = jsonencode({ "en-US" = "one" }) },
# pin cysp/contentful to "= 0.0.62", and run terraform init.
# Point CONTENTFUL_URL at the local CMA test server with space/environment
# registered, set CONTENTFUL_MANAGEMENT_ACCESS_TOKEN to its synthetic
# ValidAccessToken, and run terraform apply. The release creates and publishes
# the Entry. The upgrade tests use a copy of that state with the current provider.
terraform {
  required_providers {
    contentful = {
      source = "cysp/contentful"
    }
  }
}

resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields          = { managed = { "en-US" = jsonencode("one") } }
}
