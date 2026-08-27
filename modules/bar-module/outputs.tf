# Same pattern as foo-module: this data source implicitly depends on
# local_file.output, so it can't be read until after that resource is
# applied, forcing the `value` output to be unknown until apply.
data "local_file" "output" {
  filename = local_file.output.filename
}

output "value" {
  description = "input_val, read back from disk after apply."
  value       = data.local_file.output.content
}
