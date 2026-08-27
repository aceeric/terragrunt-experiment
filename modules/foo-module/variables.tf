variable "input_val" {
  description = "Base numeric value that a random integer will be added to."
  type        = number
}

variable "frobozz" {
  description = "Unused passthrough value. Present only to mirror a common pattern seen in real infrastructure code (a value threaded through many modules, only some of which actually consume it)."
  type        = string
  default     = null
}
