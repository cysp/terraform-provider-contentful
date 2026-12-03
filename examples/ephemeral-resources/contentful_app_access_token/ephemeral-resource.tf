variable "app_jwt" {
  type      = string
  sensitive = true
  ephemeral = true
}

ephemeral "contentful_app_access_token" "editorial" {
  space_id          = var.contentful_space_id
  environment_id    = var.contentful_environment_id
  app_definition_id = var.app_definition_id
  jwt               = var.app_jwt
}
