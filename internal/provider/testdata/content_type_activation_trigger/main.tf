variable "updated" {
  type    = bool
  default = false
}

resource "contentful_content_type" "article" {
  space_id          = "space"
  environment_id    = "environment"
  content_type_id   = "article"
  name              = "Article"
  description       = var.updated ? "Updated" : "First draft"
  display_field     = "title"
  activate_on_write = false
  fields = [{
    id        = "title"
    name      = "Title"
    type      = "Symbol"
    required  = true
    localized = false
  }]
  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.contentful_content_type_activate.article]
    }
  }
}

action "contentful_content_type_activate" "article" {
  config {
    space_id        = caller.space_id
    environment_id  = caller.environment_id
    content_type_id = caller.content_type_id
    version         = caller.version
  }
}

resource "contentful_editor_interface" "article" {
  space_id        = "space"
  environment_id  = "environment"
  content_type_id = contentful_content_type.article.content_type_id
  controls = [{
    field_id         = "title"
    widget_id        = var.updated ? "urlEditor" : "singleLine"
    widget_namespace = "builtin"
  }]
}
