# Terraform 1.17.3 wrote the adjacent state using cysp/contentful v0.4.0.
# In a fresh directory, use the mock server setup in ../entry-state-upgrade/resource.tf
# with version = "= 0.4.0" and the following prior configuration for fields.
# fields = { title = jsonencode({ "en-US" = "hello", "fr-FR" = "salut" }), explicit = jsonencode(null), omitted = null }
# Reject the first publication with entryRejectedPublishAdapter.
terraform {
  required_providers {
    contentful = { source = "cysp/contentful" }
  }
}

resource "contentful_entry" "test" {
  space_id        = "space"
  environment_id  = "environment"
  entry_id        = "entry"
  content_type_id = "article"
  fields = {
    title    = { "en-US" = jsonencode("hello") }
    explicit = null
  }

  lifecycle {
    ignore_changes = [fields["title"]["fr-FR"]]
  }
}
