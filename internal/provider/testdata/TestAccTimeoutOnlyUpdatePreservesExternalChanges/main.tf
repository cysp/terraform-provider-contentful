variable "timeouts" {
  type    = object({ update = string })
  default = null
}

import {
  to = contentful_app_definition.test
  id = "org/app"
}

resource "contentful_app_definition" "test" {
  organization_id = "org"
  name            = "Test"
  src             = "https://planned.example.invalid/"
  locations       = [{ location = "app-config" }]
  timeouts        = var.timeouts
}

resource "contentful_resource_provider" "test" {
  organization_id      = contentful_app_definition.test.organization_id
  app_definition_id    = contentful_app_definition.test.app_definition_id
  resource_provider_id = "provider"
  function_id          = "planned"
  timeouts             = var.timeouts
}

resource "contentful_resource_type" "test" {
  organization_id       = contentful_resource_provider.test.organization_id
  app_definition_id     = contentful_resource_provider.test.app_definition_id
  resource_type_id      = "provider:type"
  name                  = "Test"
  default_field_mapping = { title = "{ /planned }" }
  timeouts              = var.timeouts
}

resource "contentful_live_preview_variables" "test" {
  space_id       = "space"
  environment_id = "master"
  variables      = jsonencode({ example = "planned" })
  timeouts       = var.timeouts
}
