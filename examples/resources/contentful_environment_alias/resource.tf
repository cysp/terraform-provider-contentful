# A space administrator must enable environment aliases.
# Your Contentful subscription must include custom aliases such as staging.
# Choose an existing target environment with status ready.
resource "contentful_environment_alias" "example" {
  space_id              = var.contentful_space_id
  environment_alias_id  = "staging"
  target_environment_id = "staging-yyyy-mm-dd"
}
