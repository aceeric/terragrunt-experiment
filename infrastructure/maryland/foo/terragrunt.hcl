include "root" {
  path   = find_in_parent_folders("root.hcl")
  expose = true
}

terraform {
  source = "../../../modules/foo-module"
}

inputs = {
  input_val = 200
  frobozz   = include.root.locals.frobozz
}
