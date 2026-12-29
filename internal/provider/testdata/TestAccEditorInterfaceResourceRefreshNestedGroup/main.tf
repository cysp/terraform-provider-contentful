resource "contentful_editor_interface" "test" {
  space_id        = "space"
  environment_id  = "master"
  content_type_id = "article"

  editor_layout = [{
    group = {
      group_id = "main"
      name     = "Main"
      items = [{
        group = {
          group_id = "nested"
          name     = "Nested"
          items    = [{ field = { field_id = "title" } }]
        }
      }]
    }
  }]

  controls = [{
    field_id         = "title"
    widget_namespace = "builtin"
    widget_id        = "singleLine"
    settings         = jsonencode({ help = "text" })
  }]

  group_controls = [{
    group_id         = "main"
    widget_namespace = "builtin"
    widget_id        = "topLevelTab"
    settings         = jsonencode({ collapsed = false, help = "text" })
  }]

  sidebar = [{
    widget_namespace = "sidebar-builtin"
    widget_id        = "publication-widget"
    settings         = jsonencode({ collapsed = false, help = "text" })
    disabled         = false
  }]

  timeouts = {
    create = "1m"
    read   = "1m"
    update = "1m"
  }
}
