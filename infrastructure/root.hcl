locals {
  frobozz = 100
}

# Give every unit its own persistent local statefile next to its
# terragrunt.hcl, rather than inside the ephemeral .terragrunt-cache
# directory that terragrunt regenerates on every run.
remote_state {
  backend = "local"

  generate = {
    path      = "backend.tf"
    if_exists = "overwrite"
  }

  config = {
    path = "${get_terragrunt_dir()}/terraform.tfstate"
  }
}
