# terraform-provider-allinkl

[![CI](https://github.com/johnnycube/terraform-provider-allinkl/actions/workflows/check.yml/badge.svg)](https://github.com/johnnycube/terraform-provider-allinkl/actions/workflows/check.yml)
[![License](https://img.shields.io/badge/license-MPL--2.0-blue.svg)](LICENSE)

Documentation: <https://allinkl.johanneskueber.com/terraform/>

A Terraform and OpenTofu provider for all-inkl.com (KAS) hosting. It manages
DNS records, mailboxes, mail forwards and subdomains through the KAS SOAP API,
and exposes the account's domains as a data source.

The provider is the Terraform layer over
[kasapi](https://github.com/johnnycube/kasapi), a standalone Go client. The
split is deliberate: kasapi knows nothing about Terraform, and the provider
contains no SOAP or session handling. A new resource type is a typed service
in the library plus a resource here.

> **Unofficial.** Not affiliated with, endorsed by, or supported by
> all-inkl.com (Neue Medien Münnich GmbH). "all-inkl" and "KAS" name the
> service this talks to, nothing more. No warranty — see [LICENSE](LICENSE).

## Using the provider

```terraform
terraform {
  required_providers {
    allinkl = {
      source  = "johnnycube/allinkl"
      version = "~> 1.0"
    }
  }
}

provider "allinkl" {
  # or set KAS_LOGIN / KAS_PASSWORD in the environment
  login    = "w0123456"
  password = var.kas_password
}
```

For an account with two-factor authentication, `otp` or `KAS_OTP` supplies the
one-time PIN. It serves one login, so it suits a single run; an unattended
pipeline needs an account without two-factor authentication.

The same configuration works with OpenTofu — the registry resolves
`johnnycube/allinkl` for both.

## Resources

### `allinkl_dns_record`

```hcl
resource "allinkl_dns_record" "www" {
  zone = "example.com"   # forces replacement when changed
  name = "www"           # "" for the zone apex
  type = "A"             # forces replacement; KAS cannot change a record's type in place
  data = "203.0.113.10"
  aux  = 0               # MX/SRV priority, default 0
}
```

Import with `terraform import allinkl_dns_record.www example.com/12345`. Record
IDs come from the `allinkl_dns_records` data source.

### `allinkl_mail_account` and `allinkl_mail_forward`

```hcl
ephemeral "random_password" "info" {
  length = 32
}

resource "allinkl_mail_account" "info" {
  local_part          = "info"          # forces replacement
  domain              = "example.com"   # forces replacement
  password_wo         = ephemeral.random_password.info.result
  password_wo_version = 1               # bump to rotate
  copy_addresses      = ["archive@example.org"]
  sender_aliases      = ["contact@example.com"]  # FROM addresses when sending
}

resource "allinkl_mail_forward" "sales" {
  local_part = "sales"
  domain     = "example.com"
  targets    = ["alice@example.org", "bob@example.org"]   # a set of 1–10 targets
}
```

A mailbox also takes `state` (`active`, `receive_disabled`, `forbidden`),
`allowed_clients`, `webmail_autologin`, `filters` and a `responder` block for
the autoresponder; see the resource documentation. Each filter is an object
with a `name` from `allinkl_mail_filters` and, for content filters, an `action`
(`delete`, `mark`, `move`, `forward`) with a `target` for `move` and `forward`:

```hcl
  filters = [
    { name = "rspamd" },
    { name = "spamc_move", action = "move", target = "Junk" },
  ]
```

`filters` is not read back: KAS reports active filters under other names than
the ones it accepts, so a filter changed in the panel is not detected as
drift. `spam_filters` shows what KAS reports. Address arguments — `targets`,
`copy_addresses`, `sender_aliases`, `allowed_clients` and the database's
`allowed_hosts` — are sets: order carries no meaning at KAS, so none shows up
as a diff. The account `id` is the
KAS-assigned mail login (`m1234567`), which is also the IMAP/SMTP username. KAS has no standalone alias objects: `sender_aliases` are
the addresses a mailbox may use in the FROM header when sending; to receive
mail under an alias, create an `allinkl_mail_forward` pointing at the mailbox.

`password_wo` is a write-only argument (Terraform or OpenTofu 1.11+): it reaches
KAS but never the plan or state, so it can come from an ephemeral resource.
KAS never returns a password, so a new value takes effect only when
`password_wo_version` changes. The value can be generated or your own, for
example from a sensitive variable set in `terraform.tfvars`. `password` is the
alternative for older Terraform/OpenTofu versions: it applies a changed value
directly but stores it in the plan and state. Creating a mailbox needs one of
the two.

Import: `terraform import allinkl_mail_account.info m1234567` (or an `import`
block) and `terraform import allinkl_mail_forward.sales sales@example.com`. An
imported mailbox without a password in the configuration keeps its KAS
password; `password_wo_version` or `password` sets it on the next apply.

### `allinkl_subdomain` and `allinkl_domain_settings`

```hcl
resource "allinkl_subdomain" "blog" {
  name        = "blog"
  domain      = "example.com"
  path        = "/blog/"
  php_version = "8.4"
}

resource "allinkl_subdomain" "shop" {
  name            = "shop"
  domain          = "example.com"
  path            = "https://shop.example.org"   # the redirect target
  redirect_status = 301
}

# Settings of a domain that already exists in the account.
resource "allinkl_domain_settings" "main" {
  domain      = "example.com"
  php_version = "8.4"
}
```

Both carry `path`, `redirect_status`, `php_version` and `active`, and report the
TLS state of the host as `tls`. A subdomain created without `php_version` gets
the KAS default, which the API documents as 7.1 — set one.

`allinkl_domain_settings` adopts a domain; it never registers, transfers or
deletes one, and destroying it only forgets the domain. Settings left out of
the configuration keep the value the domain has — the domain existed before
the resource, so there is no default to reset it to. Import with
`terraform import allinkl_subdomain.blog blog.example.com` and
`terraform import allinkl_domain_settings.main example.com`. The subdomain
import splits the host name at the longest domain of the account that ends
it, so `a.b.example.com` imports as name `a.b` in `example.com`.

### `allinkl_tls_certificate`

```hcl
resource "allinkl_tls_certificate" "www" {
  host                   = "www.example.com"
  certificate            = file("certs/www.example.com.crt")
  private_key_wo         = file("certs/www.example.com.key")
  private_key_wo_version = 1
  bundle                 = file("certs/chain.pem")
  force_https            = true
  hsts_max_age           = 31536000
}
```

Installs a certificate you bring. The KAS API cannot request a Let's Encrypt
certificate — that switch exists in the KAS panel only — but `tls.lets_encrypt`
on domains and subdomains reports whether the panel issued one. A common setup
obtains the certificate with an ACME client that solves the DNS-01 challenge
through `allinkl_dns_record`, then installs it here. Destroying the resource
deactivates the certificate; KAS has no call that removes one.

### `allinkl_ftp_user`, `allinkl_database`, `allinkl_cronjob`, `allinkl_ddns_user`

```hcl
resource "allinkl_ftp_user" "logs" {
  path                = "/logs/"
  comment             = "log reader"
  password_wo         = var.ftp_password
  password_wo_version = 1
  write               = false   # read, write, list and virus_scan default to true
}

resource "allinkl_database" "shop" {
  comment             = "shop"
  password_wo         = var.database_password
  password_wo_version = 1
  allowed_hosts       = ["203.0.113.7"]
}

resource "allinkl_cronjob" "nightly" {
  comment = "nightly import"
  url     = "example.com/cron.php"   # without the protocol; protocol defaults to https
  minute  = "30"
  hour    = "3"
}

resource "allinkl_ddns_user" "home" {
  zone                = "example.com"
  label               = "home"
  comment             = "at home"
  password_wo         = var.ddns_password
  password_wo_version = 1
  target_ip           = "203.0.113.4"   # initial address, used on create
}
```

KAS assigns the logins (`f0123456`, `d0123456`, `dyn0123456`) and the cronjob
id; each is the resource `id` and the import id. `target_ip` is the address
the host starts with — the DDNS client moves it afterwards, so a changed value
only updates the state and an import takes the live address.

Every credential comes in the two forms the mailbox has: `password_wo` (and
`http_password_wo`, `private_key_wo` on cronjobs and certificates) with its
`_wo_version`, kept out of the plan and state, and `password` (`http_password`,
`private_key`), stored in both for Terraform/OpenTofu before 1.11. Creating a
login or certificate needs one of them; an import needs neither, and without
one KAS keeps the credential it has.

## Data sources

`allinkl_dns_records` reads every record of a zone, including system records:

```hcl
data "allinkl_dns_records" "all" {
  zone = "example.com"
}
```

`allinkl_domains` reads every domain in the account with its host settings and
TLS state. Domain creation and deletion are deliberately not exposed — they
touch registration and routing, which is not safe to automate without
per-account testing. Use the data source to reference existing domains, or
`kascli exec` from the library for the raw actions.

```hcl
data "allinkl_domains" "all" {}
```

`allinkl_subdomains`, `allinkl_ftp_users`, `allinkl_databases`,
`allinkl_cronjobs` and `allinkl_ddns_users` list the objects of the same name.
`allinkl_mail_filters` lists the standard filters a mailbox may use; their names
go into `allinkl_mail_account.filters`.

## Security

- **Credentials** come from the provider block or `KAS_LOGIN` / `KAS_PASSWORD`.
  Prefer the environment variables so credentials stay out of `.tf` files;
  `*.tfvars` is git-ignored. Consider a dedicated KAS API password rather than
  the account password.
- **SHA1 auth by default.** The client sends `sha1(password)` to `KasAuth`
  rather than the plaintext (`auth_type = "plain"` opts out). The session token
  is short-lived, held in memory, and never logged.
- **Transport.** TLS 1.2 is the floor; responses are size-limited.
- **State holds secrets.** Terraform persists every attribute except write-only
  ones such as `password_wo` and `private_key_wo`, so credentials set through
  `password`, `http_password` or `private_key` end up in state. Encrypt and access-control it — encrypted remote state
  is the usual answer.
- **Validation on both layers.** Schema validators reject malformed input at
  plan time; the library re-validates (RFC 5322 addresses, non-empty IDs) before
  any request, so non-Terraform consumers get the same guarantees.

## Building

```sh
make build
```

For local development, point Terraform at the binary with a `dev_overrides`
block in `~/.terraformrc` (or `~/.tofurc`). The key must match the provider
`source` written in your configuration:

```hcl
provider_installation {
  dev_overrides {
    "registry.opentofu.org/johnnycube/allinkl" = "/path/to/binary/dir"
  }
  direct {}
}
```

`examples/local/` runs a full plan/apply/destroy against an in-process fake KAS
server, no credentials required — see its `README.md`.

kasapi is a separate module. For side-by-side development use the `go.work`
file shipped with both repositories, or the commented `replace` directive in
`go.mod`.

## Releasing

Releases are tag-driven: pushing a `vX.Y.Z` tag runs GoReleaser
(`.github/workflows/release.yml`), which cross-compiles every platform, writes
and GPG-signs a `SHA256SUMS` file, and publishes a GitHub release with the
registry manifest.

One-time setup: add the `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE` repository
secrets, then register the GPG public key with the target registry.

To cut a release, update `CHANGELOG.md`, confirm `make test` and `make testacc`
pass, then tag and push:

```sh
git tag vX.Y.Z
git push origin vX.Y.Z
```

Submit the provider and GPG public key to the OpenTofu registry
(github.com/opentofu/registry) and/or registry.terraform.io. Versioning follows
semver: patch for fixes, minor for new resources, major for breaking schema
changes.

## Testing

```sh
make tools     # pinned golangci-lint, govulncheck and go-licenses
make test      # unit tests
make testacc   # acceptance tests: a real terraform/tofu binary against the fake KAS server
make check     # lint, tests, coverage floor, audit, build and fleetlint — what CI runs
prek install   # git hooks from .pre-commit-config.yaml; pre-push runs make check
```

`make check` also needs `gitleaks`, `fleetlint` and a tofu or terraform binary
on `PATH`. [ARCHITECTURE.md](ARCHITECTURE.md) describes how the provider, kasapi
and the fake KAS fit together.

Acceptance tests run a Terraform or OpenTofu binary through full
create/update/replace/import/destroy lifecycles. They point the provider at the
in-process fake KAS server (`kasapitest`) via the `KAS_API_ENDPOINT` /
`KAS_AUTH_ENDPOINT` environment variables — an env-only, test-focused override,
deliberately not a schema attribute so a configuration cannot silently redirect
credentials elsewhere. No real credentials are needed, and CI runs them on every
push. Set `TF_ACC_TERRAFORM_PATH=tofu` to run against OpenTofu.

They do not replace one manual verification of the KAS field names against a
real account — see the notes below.

## Extending

A new object type is a change in two layers. Email was added exactly this way;
use it as the reference.

**1. API layer.** The [kasapi library](https://github.com/johnnycube/kasapi)
has typed services for DNS, mail, domains, subdomains, TLS, FTP users,
databases, cronjobs and dynamic DNS. For an object it does not cover, add a
typed service over `Client.Exec` there, mirroring the existing ones:

```go
type MailingListService struct{ c *Client }

func (s *MailingListService) Create(ctx context.Context, name, domain, password string) error {
    _, err := s.c.Exec(ctx, "add_mailinglist", map[string]any{
        "mailinglist_name":     name,
        "mailinglist_domain":   domain,
        "mailinglist_password": password,
    })
    return err
}
```

Register it in the library's `New()`: `c.MailingLists = &MailingListService{c: c}`.

**2. Terraform layer.** Add `internal/provider/<object>_resource.go` here,
following `ftp_user_resource.go` / `mail_account_resource.go`, register the
constructor in `provider.go`'s `Resources()`, add the matching actions to
`internal/fakekas`, and write a lifecycle acceptance test. The list data
sources come from one template; see `subdomains_data_source.go`.

Every object kasapi serves has its resource here. Objects the library does not
cover yet: mailing lists, directory protection, network drive users, software
installs and symlinks.

Nothing in the transport, auth or flood-protection code changes.

## Notes

- KAS serializes responses as SOAP-encoded PHP structures; the library decodes
  them generically. Verify the exact field names against the action
  documentation in the KAS panel (KAS → Tools → KAS API). The library's `kascli`
  makes this one command per action:

  ```sh
  kascli exec get_mailaccounts
  kascli exec get_dns_settings zone_host=example.com.
  kascli exec get_subdomains
  ```

  This matters in particular for the mail and subdomain actions
  (`mail_adresses`, `copy_adress_N`, `target_N`, `subdomain_path`), whose
  parameter names carry verification notes in the source.
- KAS enforces flood protection between requests. The client serializes calls
  and waits out the announced delay, so large plans apply slowly by design.
- `update_dns_settings` cannot change a record's type; the resource models this
  with `RequiresReplace` on `type` and `zone`.
- Errors surface with the KAS symbolic fault codes (`kas_login_incorrect`,
  `flood_protection`) to keep debugging direct.

## License

Mozilla Public License 2.0 — the Terraform-provider ecosystem convention. See
[LICENSE](LICENSE). The underlying kasapi library is Apache-2.0.
