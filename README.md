# Terraform Provider Google Workspace

[![Releases](https://img.shields.io/github/release/arslanbekov/terraform-provider-googleworkspace.svg)](https://github.com/arslanbekov/terraform-provider-googleworkspace/releases)
[![CI](https://github.com/arslanbekov/terraform-provider-googleworkspace/actions/workflows/ci.yml/badge.svg)](https://github.com/arslanbekov/terraform-provider-googleworkspace/actions/workflows/ci.yml)
[![LICENSE](https://img.shields.io/github/license/arslanbekov/terraform-provider-googleworkspace.svg)](https://github.com/arslanbekov/terraform-provider-googleworkspace/blob/main/LICENSE)

An actively maintained community fork of the original
[HashiCorp Google Workspace provider](https://github.com/hashicorp/terraform-provider-googleworkspace).

Manage Google Workspace users, groups, organizational units,
Chrome policies, Gmail settings and more through Terraform.

Already using `hashicorp/googleworkspace`? See
[Migrating from HashiCorp](#migrating-from-hashicorp) to switch providers
without recreating your resources.

## Why this fork?

I started maintaining this fork because I wanted to keep managing
Google Workspace through Terraform without having to work around
long-standing bugs or maintain patches privately.

HashiCorp published the last release of the original provider in
June 2022 and archived the repository in June 2025.

Several community forks helped keep the project alive, including
those maintained by SamuZad and Vandebron. This project continues
that effort under the `arslanbekov/googleworkspace` namespace.

My goal is to keep the provider reliable for everyday use,
compatible with existing Terraform configurations, and up to date
with changes to the Google Workspace APIs.

## What's different from upstream?

- Fixed perpetual plan diffs caused by custom user schemas, and custom schemas managed outside Terraform no longer cause drift.
- Existing group memberships are adopted instead of failing on duplicate membership errors.
- Secrets no longer leak: validation errors don't include the service account key, and debug logs don't include user or SMTP passwords.
- Chrome policies with fields of different types, or with 32-bit integer fields, now validate correctly.
- Gmail send-as aliases and mailbox delegates work with `access_token` authentication.
- Improved handling of eventual consistency across Google APIs.
- Current Go, Terraform Plugin SDK and Google API dependencies, with releases built on the latest Go release.

See the [CHANGELOG](CHANGELOG.md) for the full list of changes.

## Development priorities

- Fix long-standing issues inherited from the original provider.
- Keep pace with Google Workspace API changes and deprecations.
- Improve resource lifecycle handling and drift detection.
- Expand automated testing and acceptance test coverage.
- Add support for missing resources and frequently requested features.

Maintaining compatibility with existing configurations is a priority.

Issues, feature requests and pull requests are welcome.

## Quick start

Requires [Terraform](https://developer.hashicorp.com/terraform/install) >= 1.0.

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

To pick up a new release, run `terraform init -upgrade`.

## Migrating from HashiCorp

The resource schemas are compatible. Point your configuration at this provider, then move existing state over:

```bash
# 1. In required_providers, set source = "arslanbekov/googleworkspace"
#    and version = "~> 1.0". This fork's releases start at 1.0.0,
#    so an old constraint such as "~> 0.7" matches none of them.
terraform init -upgrade

# 2. Re-point resources already in state
terraform state replace-provider \
  registry.terraform.io/hashicorp/googleworkspace \
  registry.terraform.io/arslanbekov/googleworkspace

terraform plan
```

## Supported resources

| Area | Resources | Data sources |
|---|---|---|
| Users | `googleworkspace_user`, `googleworkspace_schema` | `googleworkspace_user`, `googleworkspace_users`, `googleworkspace_schema` |
| Groups | `googleworkspace_group`, `googleworkspace_group_member`, `googleworkspace_group_members`, `googleworkspace_group_settings`, `googleworkspace_dynamic_group` | `googleworkspace_group`, `googleworkspace_groups`, `googleworkspace_group_member`, `googleworkspace_group_members`, `googleworkspace_group_settings`, `googleworkspace_dynamic_group` |
| Organization | `googleworkspace_org_unit`, `googleworkspace_domain`, `googleworkspace_domain_alias` | `googleworkspace_org_unit`, `googleworkspace_domain`, `googleworkspace_domain_alias` |
| Admin roles | `googleworkspace_role`, `googleworkspace_role_assignment` | `googleworkspace_role`, `googleworkspace_privileges` |
| Gmail | `googleworkspace_gmail_send_as_alias`, `googleworkspace_user_delegate` | |
| Chrome | `googleworkspace_chrome_policy` | `googleworkspace_chrome_policy_schema` |

See the [provider documentation](https://registry.terraform.io/providers/arslanbekov/googleworkspace/latest/docs) for the full reference.

## Authentication

The provider authenticates with a service account key (`credentials`), an OAuth access token (`access_token`), or Application Default Credentials. Most resources need domain-wide delegation and a super-admin to impersonate; some can instead use admin roles assigned directly to the service account. See [Authorization and Authentication](https://registry.terraform.io/providers/arslanbekov/googleworkspace/latest/docs#authorization) for the setup and the OAuth scopes each resource needs.

## Development & testing

Building from source requires [Go](https://go.dev/doc/install) >= 1.26.

```sh
git clone https://github.com/arslanbekov/terraform-provider-googleworkspace.git
cd terraform-provider-googleworkspace
make build      # go install: the binary goes to $(go env GOBIN), or $(go env GOPATH)/bin if GOBIN is unset
```

To use a local build, add a [`dev_overrides`](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) block for `registry.terraform.io/arslanbekov/googleworkspace` to your `~/.terraformrc`.

| Command | What it does |
|---|---|
| `make test` | Unit tests |
| `make testacc` | Acceptance tests against a real Google Workspace domain |
| `make lint` | `golangci-lint` |
| `make vulncheck` | `govulncheck` |
| `make generate` | Formats `examples/` and regenerates `docs/` |

## Contributing

See [CONTRIBUTING](.github/CONTRIBUTING.md) for how to run the tests, including the environment variables acceptance tests need.

## Maintainer

This project is maintained by [Denis Arslanbekov](https://github.com/arslanbekov),
a Site Reliability Engineer based in London.

I also maintain the Terraform providers for
[SendGrid](https://registry.terraform.io/providers/arslanbekov/sendgrid/latest)
and [OpenVPN CloudConnexa](https://registry.terraform.io/providers/OpenVPN/cloudconnexa/latest).

This is an independent community project and is not affiliated
with or endorsed by Google or HashiCorp.

## Credits

- [HashiCorp](https://www.hashicorp.com/) — original provider
- [Chase (DeviaVir)](https://github.com/DeviaVir) — `terraform-provider-gsuite`, the inspiration for the original project
- [SamuZad](https://github.com/SamuZad) and Vandebron — earlier community forks

## License

[Mozilla Public License 2.0](LICENSE)
