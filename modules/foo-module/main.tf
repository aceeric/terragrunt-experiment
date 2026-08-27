# A value that cannot be known until apply time - stands in for something
# like an EKS cluster endpoint, ARN, or token that only exists once the
# cluster resource has actually been created.
resource "random_integer" "addend" {
  min = 1
  max = 1000
}

locals {
  total = var.input_val + random_integer.addend.result
}

# Written into path.module. Under plain `terraform apply` this would be the
# module source directory (shared across every caller - a foot-gun). Under
# terragrunt, each unit's source is copied into its own
# .terragrunt-cache/<hash>/... working directory, so this is actually safe
# and gives every unit (delaware/foo, maryland/foo, ...) an isolated file.
resource "local_file" "output" {
  filename = "${path.module}/output.txt"
  content  = tostring(local.total)
}
