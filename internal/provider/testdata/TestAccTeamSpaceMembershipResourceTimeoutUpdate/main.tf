variable "timeouts" {
  type    = object({ update = string })
  default = null
}

variable "roles" {
  type    = list(string)
  default = []
}

resource "contentful_team_space_membership" "test" {
  space_id = "space"
  team_id  = "team"
  admin    = false
  roles    = var.roles
  timeouts = var.timeouts

  lifecycle {
    ignore_changes = [admin]
  }
}
