variable "space_id" {
  type = string
}

variable "environment_id" {
  type = string
}

variable "content_type_id" {
  type = string
}

variable "content_type_additional_fields" {
  type    = list(string)
  default = []
}

variable "editors" {
  type = list(object({
    widget_namespace = string
    widget_id        = string
    disabled         = optional(bool)
    settings         = optional(string)
  }))
  default = null
}
