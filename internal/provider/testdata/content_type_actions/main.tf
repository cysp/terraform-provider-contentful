variable "activate" {
  type    = bool
  default = false
}

variable "description" {
  type    = string
  default = "First draft"
}

variable "draft_version" {
  type    = number
  default = 1
}

variable "target" {
  type    = string
  default = "article"
}

resource "contentful_content_type" "article" {
  space_id          = "space"
  environment_id    = "environment"
  content_type_id   = "article"
  name              = "Article"
  description       = var.description
  display_field     = "title"
  activate_on_write = var.activate
  fields = [{
    id        = "title"
    name      = "Title"
    type      = "Symbol"
    required  = true
    localized = false
  }]
}

output "version" {
  value = contentful_content_type.article.version
}

action "contentful_content_type_activate" "article" {
  config {
    space_id        = "space"
    environment_id  = "environment"
    content_type_id = var.target
    version         = var.draft_version
  }
}

action "contentful_content_type_deactivate" "article" {
  config {
    space_id        = "space"
    environment_id  = "environment"
    content_type_id = var.target
  }
}
