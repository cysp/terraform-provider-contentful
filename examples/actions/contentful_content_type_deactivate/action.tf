action "contentful_content_type_deactivate" "article" {
  config {
    space_id        = var.space_id
    environment_id  = var.environment_id
    content_type_id = "article"
  }
}

# terraform apply -invoke=action.contentful_content_type_deactivate.article
