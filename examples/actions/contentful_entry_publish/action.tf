action "contentful_entry_publish" "article" {
  config {
    space_id       = var.space_id
    environment_id = var.environment_id
    entry_id       = var.entry_id
    version        = var.reviewed_version
  }
}

# terraform apply -invoke=action.contentful_entry_publish.article
