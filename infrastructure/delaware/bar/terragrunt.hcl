include "root" {
  path   = find_in_parent_folders("root.hcl")
  expose = true
}

terraform {
  source = "../../../modules/bar-module"
}

dependency "foo" {
  config_path = "../foo"

  # Lets `terragrunt init` / `validate` / `plan` succeed even before foo has
  # ever been applied. Real `apply` always uses foo's real output - this
  # value is never used during an actual apply because by then foo's state
  # already has a real, known value.
  mock_outputs                            = { value = "0" }
  mock_outputs_allowed_terraform_commands = ["init", "validate", "plan"]
}

inputs = {
  input_val = tonumber(dependency.foo.outputs.value)
  frobozz   = include.root.locals.frobozz
}
