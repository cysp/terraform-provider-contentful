resource "contentful_tag" "example" {
  space_id       = "space"
  environment_id = "environment"
  tag_id         = "example"
  name           = "Example"
  visibility     = "private"
}
