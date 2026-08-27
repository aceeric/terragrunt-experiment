# Deploy a stack

## Prepare

1. As directed by the project-level README: build and install the provider, and edit the `provider-mirror.tfrc` file in the repo root.
2. Set current working directory to be the cloned repository root.

## Deploy

```
export TF_CLI_CONFIG_FILE=$(realpath provider-mirror.tfrc)
pushd infrastructure/delaware
terragrunt run --all --non-interactive -- apply
```

Or with debug logging:

```
TF_LOG=DEBUG TF_LOG_PATH=debug.log terragrunt run --all --non-interactive -- apply
find . -name '*.log'
```

## Examine state

> These commands from the `infrastructure` directory:

`--filter` is this terragrunt version's (1.0.x's redesigned CLI) mechanism for scoping a run `--all` to a subset of the discovered units by path glob, relative to wherever you invoke terragrunt from. This filter form requires the trailing `/**` or `/*` glob, not just the bare directory name.

Just `delaware`:

```sh
terragrunt run --all --filter="delaware/**" --non-interactive -- state list
```

Just `maryland`:

```sh
terragrunt run --all --filter="maryland/**" --non-interactive -- state list
```

Both (union — repeat --filter, OR semantics):

```sh
terragrunt run --all --filter="delaware/**" --filter="maryland/**" --non-interactive -- state list

# or

terragrunt state --all --non-interactive ls

```

A single unit:

```sh
terragrunt run --all --filter="delaware/bar" --non-interactive -- state list
```

Outputs work the same way (requires both units to have been deployed **first**):

```sh
terragrunt run --all --filter="delaware/**" --non-interactive -- output
```

You can descend into any stack and any module and experiment with the various state commands. E.g.:

From the `delaware` directory:

```
terragrunt state --all --non-interactive ls
terragrunt state --all --filter="bar" --non-interactive ls
```

From the `delaware/bar` directory:

```
terragrunt state --all --non-interactive ls
```

## Clean up

From the `infrastructure` directory:

```
find . \( -name ".terra*" -o -name "*.log" -o -name "terraform.tfstate" \) | xargs rm -rf
popd
```

## The dependency chain

`delaware/bar/terragrunt.hcl` and `maryland/bar/terragrunt.hcl` each declare:

```hcl
dependency "foo" {
  config_path = "../foo"
  mock_outputs                            = { value = "0" }
  mock_outputs_allowed_terraform_commands = ["init", "validate", "plan"]
}

inputs = {
  input_val = tonumber(dependency.foo.outputs.value)
}
```

- `mock_outputs` lets `terragrunt init`, `validate`, and `plan` succeed on `bar` even before `foo` has ever been applied (terragrunt substitutes the mock so it isn't blocked reading real state that doesn't exist yet).
- `apply` is deliberately *not* in `mock_outputs_allowed_terraform_commands`, so a bare `terragrunt apply` in `bar` will fail with a clear error unless `foo` has already been applied and has real state to read.
- `terragrunt run --all -- apply` (from `infrastructure/`, or from inside `delaware/`/`maryland/`) reads this `dependency` block to build a dependency graph and automatically applies `foo` before `bar` in each environment. `delaware` and `maryland` have no dependency on each other, so they run in parallel. (Verified directly: `plan --all` starts `delaware/foo` and `maryland/foo` together, and reports `delaware/bar` / `maryland/bar` as blocked on their respective `foo` unit.)

>  Note: Terragrunt v1.0.5 redesigned the CLI - the old `terragrunt run-all apply` from earlier Terragrunt versions is now `terragrunt run --all -- apply` (or the shortcut `terragrunt apply --all`).

## Validate

After deploying `delaware`, `maryland`, or both, confirm foo and bar agree in each environment:

```sh
# delaware
cat delaware/foo/.terragrunt-cache/*/*/output.txt 
cat delaware/bar/.terragrunt-cache/*/*/output.txt

# maryland
cat maryland/foo/.terragrunt-cache/*/*/output.txt
cat maryland/bar/.terragrunt-cache/*/*/output.txt
```

Each pair should match (foo's `input_val + random` == bar's `input_val`, since bar's `input_val` *is* foo's output). To see the ordering constraint bite, try applying bar on its own before foo has ever been applied:

```sh
cd delaware/bar
terragrunt apply
```

This should fail because `apply` isn't in `bar`'s `mock_outputs_allowed_terraform_commands`, while `terragrunt plan` in the same directory will succeed using the mock.

## A note on `include ... { expose = true }`

Every unit's `terragrunt.hcl` sets `expose = true` on its `include "root"` block. Without it, `include.root.locals.frobozz` is not accessible at all - `include.root` only exposes the merged config by default, not `locals`, and referencing it throws `Unsupported attribute: This object does not have an attribute named "root"`.

## The simulated provider

`bar-module` has a real (if tiny and unpublished) `clusterconn` provider
wired into it, in `providers/terraform-provider-clusterconn/`. It stands in
for something like the `helm` provider: its provider block takes a single
`input_val` value, and it has exactly one resource, `clusterconn_testme`,
which exists solely to make the provider "used" (see below for why that
matters).

```hcl
provider "clusterconn" {
  input_val = var.input_val
}
```

`bar-module`'s clusterconn provider is wired directly from the same `var.input_val` that `bar` already writes to `output.txt`, which itself comes straight from `dependency.foo.outputs.value` in `delaware/bar/terragrunt.hcl` and `maryland/bar/terragrunt.hcl`:

```hcl
inputs = {
  input_val = tonumber(dependency.foo.outputs.value)
}
```

**This is the actual proof for the exercise.** The classic failure mode - `Error: Invalid provider configuration - the configuration for provider "helm" depends on values that cannot be determined until apply` - happens when a provider block's arguments reference an attribute of a resource *in the same Terraform run/state* (e.g. an `aws_eks_cluster.this.endpoint` computed at apply time). Terraform must be able to configure every provider before it plans *anything*, so a same-run dependency like that is a hard error.

Splitting the EKS-cluster-equivalent (`foo`) and the helm-consuming-equivalent (`bar`) into separate terragrunt units sidesteps this entirely: by the time Terraform is invoked for `bar`, terragrunt has already read `foo`'s *real* state via the `dependency` block and resolved `var.input_val` down to a plain, fully-known number. From `bar`'s Terraform's point of view, there's no unknown value at provider configuration time at all - it's just an ordinary input variable. The dependency on "a value that doesn't exist until after another apply" is real, but it's satisfied *before* Terraform ever runs for `bar`, not during its plan.
