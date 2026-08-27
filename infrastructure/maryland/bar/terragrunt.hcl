include "root" {
  path   = find_in_parent_folders("root.hcl")
  expose = true
}

terraform {
  source = "../../../modules/bar-module"
}

dependency "foo" {
  config_path = "../foo"

  mock_outputs                            = { value = "0" }
  mock_outputs_allowed_terraform_commands = ["init", "validate", "plan"]
}

inputs = {
  input_val = tonumber(dependency.foo.outputs.value)
  frobozz   = include.root.locals.frobozz
}
