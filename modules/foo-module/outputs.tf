# This data source references local_file.output's `filename` attribute, so
# Terraform builds an implicit dependency on that resource. Because the
# resource doesn't exist yet on a first apply, Terraform defers reading this
# data source until *after* local_file.output has been created - it cannot
# be read during the plan-time refresh.
#
# Net effect: the `value` output below is unknown at plan time and only
# resolves once `apply` actually runs, exactly like a real EKS cluster's
# endpoint/certificate/token being unknown until the cluster resource is
# created.
data "local_file" "output" {
  filename = local_file.output.filename
}

output "value" {
  description = "input_val + a random integer, read back from disk after apply."
  value       = data.local_file.output.content
}
