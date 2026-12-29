resource "contentful_webhook" "test" {
  space_id = "space"
  active   = true
  name     = "Planned webhook"
  url      = "https://example.com/planned"
  topics   = ["Entry.create", "Entry.save"]

  filters = [{
    not = {
      equals = {
        doc   = "sys.type"
        value = "Entry"
      }
    }
  }]

  http_basic_username = "username"
  http_basic_password = "password"

  headers = {
    X-Test = {
      value  = "header-value"
      secret = false
    }
  }

  transformation = {
    method                 = "POST"
    content_type           = "application/json"
    include_content_length = true
    body                   = jsonencode({ a = 1, b = 2 })
  }

  timeouts = {
    create = "1m"
    read   = "1m"
    update = "1m"
    delete = "1m"
  }
}
