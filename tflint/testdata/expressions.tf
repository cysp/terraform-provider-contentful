variable "ids" { type = list(string) }
variable "unknown_rule" { type = string }
variable "threshold" {}
locals {
  bad_size = jsonencode({ size = { min = "banana" } })
}
resource "contentful_content_type" "article" {
  fields = [
    {
      type = "Array"
      items = { type = "Link", link_type = "Entry", validations = [
        jsonencode({ linkContentType = ["article"] }),
        jsonencode({
          link_content_type = var.ids
        })
      ] }
    },
    {
      type = "Text"
      validations = [
        local.bad_size,
        var.unknown_rule,
        jsonencode({ size = { min = var.threshold, max = length(var.ids) } }),
        "{\"newConstraint\":true}",
        # tflint-ignore: contentful_field_validation_advisory
        jsonencode({ reg_exp = {} })
      ]
    }
  ]
}

resource "contentful_app_definition" "unrelated" {
  fields = [{ validations = ["{}"] }]
}
