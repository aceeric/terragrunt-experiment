variable "input_val" {
  description = "Numeric value written to disk. In this project it is fed in from foo-module's output, one level up in terragrunt."
  type        = number
}

variable "frobozz" {
  description = "Unused passthrough value. Present only to mirror a common pattern seen in real infrastructure code (a value threaded through many modules, only some of which actually consume it)."
  type        = string
  default     = null
}

