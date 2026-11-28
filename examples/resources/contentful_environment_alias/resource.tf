# A Space admin must enable environment aliases. The plan must support custom aliases such as staging.
# This example points staging at an existing environment that is already ready.
resource "contentful_environment_alias" "example" {
  space_id              = var.contentful_space_id
  environment_alias_id  = "staging"
  target_environment_id = "staging-yyyy-mm-dd"
}
