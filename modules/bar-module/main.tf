resource "local_file" "output" {
  filename = "${path.module}/output.txt"
  content  = tostring(var.input_val)
}

# ---------------------------------------------------------------------------
# Simulated provider
#
# clusterconn stands in for something like the `helm` provider, whose
# provider block needs a value (cluster endpoint/token/etc.) that only
# exists after another module's resources have been applied - here,
# foo-module's output, arriving as var.input_val (the same value written to
# output.txt above).
#
# Note the ordering that makes this safe: by the time Terraform evaluates
# this provider block, var.input_val is already a plain, fully known
# number. The "value not known until after apply" problem was already
# resolved one layer up, by terragrunt's `dependency` block reading
# foo-module's *real* state - not by a data source or resource reference
# inside this same Terraform run. That's the crux of why splitting the EKS
# cluster and the helm-consuming resources into separate
# modules/terragrunt units sidesteps the classic
# "provider config depends on values that cannot be determined until
# apply" error.
#
# clusterconn_testme below exists ONLY to make this provider block "used":
# Terraform/OpenTofu never calls a provider's Configure method at all if
# nothing in the configuration actually references that provider - see the
# top-level README's caveat on this. With clusterconn_testme present,
# Configure() genuinely runs, and its input_val output attribute plus a
# TF_LOG=DEBUG log line both let you confirm the real value actually got
# there (see "Verifying it actually ran" in the top-level README).
# ---------------------------------------------------------------------------
provider "clusterconn" {
  input_val = var.input_val
}

resource "clusterconn_testme" "bar" {}
