variable "default_locale_code" { type = string }

resource "contentful_entry" "author" {
  space_id        = var.contentful_space_id
  environment_id  = var.contentful_environment_id
  content_type_id = "author"

  fields = {
    name = { (var.default_locale_code) = jsonencode("Ursula Le Guin") }
  }
}
