resource "contentful_role" "test" {
  space_id    = "space"
  name        = "Planned role"
  description = "Planned description"

  permissions = {
    ContentModel = ["read"]
  }

  policies = [{
    actions    = ["read", "create"]
    constraint = jsonencode({ equals = [{ doc = "sys.type" }, "Entry"] })
    effect     = "allow"
  }]

  timeouts = {
    create = "1m"
    read   = "1m"
    update = "1m"
    delete = "1m"
  }
}
