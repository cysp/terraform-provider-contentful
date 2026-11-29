action "contentful_content_type_activate" "article" {
  config {
    space_id        = var.space_id
    environment_id  = var.environment_id
    content_type_id = "article"
    version         = 7
  }
}

# terraform apply -invoke=action.contentful_content_type_activate.article
