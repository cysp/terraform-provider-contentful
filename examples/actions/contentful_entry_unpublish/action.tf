action "contentful_entry_unpublish" "article" {
  config {
    space_id       = var.space_id
    environment_id = var.environment_id
    entry_id       = var.entry_id
  }
}

# terraform apply -invoke=action.contentful_entry_unpublish.article
