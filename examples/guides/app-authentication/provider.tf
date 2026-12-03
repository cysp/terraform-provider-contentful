terraform {
  required_version = ">= 1.10"

  required_providers {
    contentful = {
      source = "cysp/contentful"
    }
  }
}

variable "app_definition_id" { type = string }
variable "contentful_space_id" { type = string }
variable "contentful_environment_id" { type = string }

variable "app_private_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

provider "contentful" {
  alias = "issuer"
}

ephemeral "contentful_app_jwt" "editorial" {
  provider          = contentful.issuer
  app_definition_id = var.app_definition_id
  private_key       = var.app_private_key
}

ephemeral "contentful_app_access_token" "editorial" {
  provider          = contentful.issuer
  space_id          = var.contentful_space_id
  environment_id    = var.contentful_environment_id
  app_definition_id = var.app_definition_id
  jwt               = ephemeral.contentful_app_jwt.editorial.jwt
}

provider "contentful" {
  access_token = ephemeral.contentful_app_access_token.editorial.token
}
