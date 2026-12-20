# Terraform Provider Google Workspace

[![Releases](https://img.shields.io/github/release/arslanbekov/terraform-provider-googleworkspace.svg)](https://github.com/arslanbekov/terraform-provider-googleworkspace/releases)
[![CI](https://github.com/arslanbekov/terraform-provider-googleworkspace/actions/workflows/ci.yml/badge.svg)](https://github.com/arslanbekov/terraform-provider-googleworkspace/actions/workflows/ci.yml)
[![LICENSE](https://img.shields.io/github/license/arslanbekov/terraform-provider-googleworkspace.svg)](https://github.com/arslanbekov/terraform-provider-googleworkspace/blob/main/LICENSE)

> **Why this fork?** Google does not maintain an official Terraform provider for Google Workspace.
> The only one that existed was built by HashiCorp, abandoned in 2022, and [archived in June 2025](https://github.com/hashicorp/terraform-provider-googleworkspace).
> Community forks (SamuZad, Vandebron) kept it alive but didn't fix critical bugs.
> This fork fixes the bugs, updates dependencies, and keeps the provider usable.

This provider manages Google Workspace through the Admin SDK and related Google APIs:

| Area | Resources | Data sources |
|---|---|---|
| Users | `googleworkspace_user`, `googleworkspace_schema` | `googleworkspace_user`, `googleworkspace_users`, `googleworkspace_schema` |
| Groups | `googleworkspace_group`, `googleworkspace_group_member`, `googleworkspace_group_members`, `googleworkspace_group_settings`, `googleworkspace_dynamic_group` | `googleworkspace_group`, `googleworkspace_groups`, `googleworkspace_group_member`, `googleworkspace_group_members`, `googleworkspace_group_settings`, `googleworkspace_dynamic_group` |
| Organization | `googleworkspace_org_unit`, `googleworkspace_domain`, `googleworkspace_domain_alias` | `googleworkspace_org_unit`, `googleworkspace_domain`, `googleworkspace_domain_alias` |
| Admin roles | `googleworkspace_role`, `googleworkspace_role_assignment` | `googleworkspace_role`, `googleworkspace_privileges` |
| Gmail | `googleworkspace_gmail_send_as_alias`, `googleworkspace_user_delegate` | |
| Chrome | `googleworkspace_chrome_policy` | `googleworkspace_chrome_policy_schema` |

## What's different from upstream

**Bug fixes:**
- **Fix custom_schemas permadiff** ([upstream #121](https://github.com/hashicorp/terraform-provider-googleworkspace/issues/121)) — `custom_schemas` blocks showed perpetual diffs on every plan because the Google API returns schemas as an unordered map, but the provider compared them positionally. Fixed by sorting schemas by name.
- **Ignore unmanaged custom schemas** — `googleworkspace_user` only keeps the `custom_schemas` declared in your configuration, so schemas set outside Terraform (for example when a user moves between org units) no longer cause drift.
- **Adopt existing group members** — `googleworkspace_group_member` takes over a membership that already exists (insert returns `409`) instead of failing.
- **Fix credential leak in error messages** — validation errors previously included the full service account JSON (with private key) in the error output. Now only the error reason is shown.
- **Fix panic in DiffSuppressFunc** — a `json.Marshal` failure in `custom_schemas` diff suppression crashed the entire Terraform process. Now returns safely.
- **Fix eventual consistency check** — `reachedConsistency` used strict equality (`==`) instead of `>=`, causing false negatives.
- **Gmail resources work with `access_token` authentication** — `googleworkspace_gmail_send_as_alias` and `googleworkspace_user_delegate` used to drop `access_token` and `service_account` when impersonating the mailbox owner.
- **`googleworkspace_org_unit` reports errors during create** — errors while waiting for a new org unit to become consistent were silently ignored.
- **No secrets in debug logs** — user passwords and send-as SMTP passwords were written to `TF_LOG=DEBUG` output in plain text.
- **Chrome policy validation** ([upstream #471](https://github.com/hashicorp/terraform-provider-googleworkspace/issues/471)) — each value is checked against its own field, so policies with mixed field types and 32-bit integer fields validate correctly.
- **`googleworkspace_group_settings` handles deleted groups** — it is removed from state instead of failing the refresh.

**Modernization:**
- Built with the latest Go release; the latest `google.golang.org/api`, `terraform-plugin-sdk` v2 and all transitive dependencies.
- Credentials JSON is checked against the supported credential types instead of using the deprecated, unvalidated `google.CredentialsFromJSON`.
- CI runs build, unit tests (minimum and latest Go), `golangci-lint`, `govulncheck`, and a check that `docs/` matches the provider schema.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/install) >= 1.0
- [Go](https://go.dev/doc/install) >= 1.26 (only for building from source)

## Usage

```hcl
terraform {
  required_providers {
    googleworkspace = {
      source  = "arslanbekov/googleworkspace"
      version = "~> 1.0"
    }
  }
}

provider "googleworkspace" {
  customer_id             = "C01xxxxxx"
  impersonated_user_email = "admin@example.com"
  credentials             = "/path/to/service-account-key.json"
}
```

The provider authenticates with a service account key (`credentials`), an OAuth access token (`access_token`), or Application Default Credentials. Most resources need domain-wide delegation and a super-admin to impersonate; some can instead use admin roles assigned directly to the service account. See [Authorization and Authentication](https://registry.terraform.io/providers/arslanbekov/googleworkspace/latest/docs#authorization) for the setup and the OAuth scopes each resource needs.

## Migrating from `hashicorp/googleworkspace`

The resource schemas are compatible. Point your configuration at this provider, then move existing state over:

```bash
# 1. Change `source` in required_providers to "arslanbekov/googleworkspace"
terraform init -upgrade

# 2. Re-point resources already in state
terraform state replace-provider \
  registry.terraform.io/hashicorp/googleworkspace \
  registry.terraform.io/arslanbekov/googleworkspace

terraform plan
```

## Upgrading

```bash
terraform init -upgrade
```

## Building

```sh
git clone https://github.com/arslanbekov/terraform-provider-googleworkspace.git
cd terraform-provider-googleworkspace
make build      # installs the provider binary into $(go env GOPATH)/bin
```

To use a local build, add a [`dev_overrides`](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) block for `registry.terraform.io/arslanbekov/googleworkspace` to your `~/.terraformrc`.

Other targets: `make test` (unit tests), `make testacc` (acceptance tests against a real Workspace tenant, see [CONTRIBUTING](.github/CONTRIBUTING.md)), `make lint`, `make vulncheck`, `make generate` (regenerates `docs/`).

## Documentation

See the [provider documentation](https://registry.terraform.io/providers/arslanbekov/googleworkspace/latest/docs) for resource and data source reference.

## Credits

- [HashiCorp](https://www.hashicorp.com/) — original provider
- [Chase (DeviaVir)](https://github.com/DeviaVir) — `terraform-provider-gsuite`, the inspiration for the original project
- [SamuZad](https://github.com/SamuZad) — earlier community fork
