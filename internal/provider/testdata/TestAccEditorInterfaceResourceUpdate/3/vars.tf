variable "space_id" {
  type = string
}

variable "environment_id" {
  type    = string
  default = "master"
}

variable "content_type_id" {
  type = string
}

variable "sidebar_settings" {
  type = map(string)
}
