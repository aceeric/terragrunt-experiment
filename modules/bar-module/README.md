# bar-module

- Takes `input_val` (number) and an unused `frobozz` var. (The `frobozz` var illustrates a common patern of `root.hcl` configuring a module.)
- Writes `input_val` straight to `output.txt` in its own module directory.
- Outputs `value` the same read-the-file-back way as `foo-module`, for the same reason (keeps the "unknown until apply" property, even though here the underlying value is already known).

## `path.module`

The module writes to `${path.module}/output.txt`. Under plain `terraform apply` this would point at the shared module *source* directory - a real footgun if two callers used the same module concurrently. Under terragrunt it's fine: each unit (`delaware/foo`, `maryland/foo`, ...) copies its module source into its own `.terragrunt-cache/<hash>/...` working directory before running terraform there, so `path.module` is unique per unit.
