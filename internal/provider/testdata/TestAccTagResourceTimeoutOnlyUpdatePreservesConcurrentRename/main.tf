variable "timeouts" {
  type    = object({ update = string })
  default = null
}

resource "contentful_tag" "test" {
  space_id       = "space"
  environment_id = "master"
  tag_id         = "tag"
  visibility     = "private"
  name           = "planned"
  timeouts       = var.timeouts
}
