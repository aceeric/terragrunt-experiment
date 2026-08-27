# foo-module

- Takes `input_val` (number) and an unused `frobozz` var. (The `frobozz` var illustrates a common patern of `root.hcl` configuring a module.)
- Generates a random integer (`random_integer.addend`) and adds it to `input_val`.
- Writes the sum to `output.txt` in its own module directory (`local_file.output`).
- Outputs `value` by reading that file back with a `data.local_file` block. Because the data source references `local_file.output`, Terraform can't read it until that resource has been created - so `value` is unknown at plan time and only resolves during `apply`.

## `path.module`

The module writes to `${path.module}/output.txt`. Under plain `terraform apply` this would point at the shared module *source* directory - a real footgun if two callers used the same module concurrently. Under terragrunt it's fine: each unit (`delaware/foo`, `maryland/foo`, ...) copies its module source into its own `.terragrunt-cache/<hash>/...` working directory before running terraform there, so `path.module` is unique per unit.
