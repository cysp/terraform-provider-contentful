---
page_title: "Authenticate as an installed app"
description: |-
  Use an installed Contentful app's private key to manage content in its environment.
---

# Authenticate as an installed app

Use the private key that matches a [public key registered on the app definition](../resources/app_key). Contentful accepts a JWT signed with that key and issues a token with the [app's permissions](https://www.contentful.com/developers/docs/extensibility/app-framework/app-identity/) in the [environment where the app is installed](../resources/app_installation).

Supply the app definition ID, space ID, and concrete environment ID. Set `TF_VAR_app_private_key` to the PEM contents of the private key in both the plan and apply jobs.

```terraform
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
```

Applying a saved plan obtains a fresh ten-minute app access token. If a plan or apply outlasts its token, subsequent requests can fail with HTTP 401.

## Publish an Entry

In an environment with the [Author content type](../resources/content_type#example-usage), this configuration creates and publishes an Entry as the app. Supply the environment's default locale code for the non-localized `name` field.

```terraform
variable "default_locale_code" { type = string }

resource "contentful_entry" "author" {
  space_id        = var.contentful_space_id
  environment_id  = var.contentful_environment_id
  content_type_id = "author"

  fields = {
    name = { (var.default_locale_code) = jsonencode("Ursula Le Guin") }
  }
}
```
