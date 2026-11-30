# Changelog

## v0.5.1 (2026-11-30)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.7.0.

Changed:

- `allinkl_mail_account.password` is no longer deprecated. It is the option
  for Terraform and OpenTofu before 1.11 and for configurations that accept
  the password in an encrypted state; `password_wo` stays the recommendation
  where it is available. The documentation describes both, including a
  password of your own from a sensitive variable.

## v0.5.0 (2026-11-29)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.7.0.

Added:

- `allinkl_mail_account.password_wo` and `password_wo_version`. The
  write-only password reaches KAS but never the plan or state, so it can come
  from an ephemeral resource such as `ephemeral "random_password"`. It is sent
  on create and whenever `password_wo_version` changes — KAS cannot report a
  password, so a new value alone is not detected. Needs Terraform or OpenTofu
  1.11.

Changed:

- `allinkl_mail_account.password` is optional and deprecated; it still works
  and still stores the value in state. Creating a mailbox needs `password_wo`
  or `password`. An imported mailbox needs neither: without a password in the
  configuration no password is sent and the KAS password stays as it is, also
  when a managed mailbox drops its `password` argument.
- The mail account schema is at version 1. The upgrade from older state drops
  the stored `password`, so configurations that use `password_wo` or no
  password keep none in state. A configuration that still sets `password`
  shows one in-place update that sends the same value to KAS again.

## v0.4.0 (2026-11-29)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.7.0.

Fixed:

- A refresh that finds no zone (`zone_not_found` — a wrong account, or a
  subdomain as `zone`) is an error and keeps the `allinkl_dns_record` in
  the state. With kasapi v0.6.0 it counted as a deleted record, so the plan
  dropped every record of the zone and recreated them.
- A create that fails after KAS created the object no longer leaves an
  orphan. `allinkl_dns_record`, `allinkl_ftp_user`, `allinkl_database`,
  `allinkl_cronjob`, `allinkl_ddns_user`, `allinkl_subdomain` and
  `allinkl_mail_account` store the new id before their follow-up calls (the
  read-back, deactivation, filters); when one of them fails, the object stays
  in the state as tainted and the next apply replaces it.
- `allinkl_dns_record` reads the record back after create and update, as the
  other resources do. A value KAS reports in another spelling — a CNAME, MX,
  NS or SRV target with a trailing dot, TXT data in quotes, a name in other
  letter case — keeps the configured spelling in the state, so it shows no
  diff.
- An invalid `KAS_SESSION_LIFETIME` is an error. It was ignored before, and
  the session lifetime fell back to the default without notice.
- A provider attribute whose value is unknown at plan time, such as `login`
  taken from another resource, is reported as such. It used to fall through
  to the environment variables and end in "Missing KAS login".

Changed:

- `allinkl_dns_record.type` accepts uppercase only. KAS reports the type in
  uppercase, so a lowercase value differed from the state on every plan and
  forced a replacement; it is now rejected at validation.
- `session_lifetime` accepts 1-30000, as documented; 0 was accepted before
  and meant the default. Leave the attribute unset for the default.
- The `zone` description of `allinkl_dns_record` states that it takes the
  registered domain, with a record below a subdomain named with dots in
  `name`.

Release:

- GoReleaser fails on an untidy `go.mod` (`go mod tidy -diff`) instead of
  tidying it on the runner, so a release builds exactly the committed module.
- The release job runs in the GitHub environment `release`, which holds the
  GPG signing secrets (see SECURITY.md).

Internal: unit tests cover the pure conversions and comparisons. The fake KAS
can fail a single action and delete objects behind the provider's back, which
the acceptance tests for partial creates and out-of-band deletion use.

## v0.3.4 (2026-11-02)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.6.0. No changes to
the schemas of resources or data sources.

Fixed, through the library:

- The flood delay between KAS requests is read where KAS reports it. The
  provider waited a fixed 2 s between calls before; it now waits what the
  server asks for, which makes most applies faster.
- A resource is removed from state only when KAS names it as missing. A fault
  about a missing prerequisite, such as the account or the domain of a mail
  address, is reported as an error instead of being taken for a deleted
  resource.
- A malformed KAS response is reported by its shape, never its content, so
  request parameters and passwords cannot end up in the provider's error
  output.
- The HTTP client refuses redirects and takes the proxy settings of the
  environment. The endpoint overrides `KAS_API_ENDPOINT` and
  `KAS_AUTH_ENDPOINT` must be https, except on the loopback interface.

Internal: the cronjob password is passed to the library separately from the
job, and subdomains are created through the library's new `Create`.

## v0.3.3 (2026-10-21)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.3.4. No changes to
the schemas of resources or data sources.

Security:

- Built with Go 1.27.3, which distrusts compromised intermediate certificates
  in crypto/x509 (GO-2026-6809, CVE-2026-111943). `go.mod` sets `go 1.27.3`.

## v0.3.2 (2026-10-14)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.3.3. No changes to
the schemas of resources or data sources.

Release:

- Each release archive has an SPDX SBOM (`*.spdx.json`), and GitHub stores a
  SLSA build provenance attestation for every archive
  (`gh attestation verify <zip> -R johnnycube/terraform-provider-allinkl`).
  `SHA256SUMS` lists the provider archives and the manifest only, and stays
  GPG-signed for the registries.

## v0.3.1 (2026-10-14)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.3.2. No changes to
the schemas of resources or data sources.

Security:

- Built with Go 1.26.9, which fixes vulnerabilities in net/http,
  net/textproto, crypto/tls and html/template of Go 1.26.8.
- golang.org/x/net v0.60.0, golang.org/x/crypto v0.57.0,
  golang.org/x/mod v0.41.0 and github.com/yuin/goldmark v1.7.17 fix the
  vulnerabilities govulncheck reports for the previous versions.

## v0.3.0 (2026-09-30)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.3.1. Every object
the library serves is now a resource.

New:

- `allinkl_domain_settings` — document root or redirect, PHP version and
  activation of a domain that exists in the account. Never registers,
  transfers or deletes a domain.
- `allinkl_tls_certificate` — installs a certificate on a host and sets the
  HTTPS redirect and HSTS. The KAS API cannot request a Let's Encrypt
  certificate; that switch exists in the panel only.
- `allinkl_ftp_user`, `allinkl_database`, `allinkl_cronjob`,
  `allinkl_ddns_user`.
- Data sources `allinkl_subdomains`, `allinkl_ftp_users`,
  `allinkl_databases`, `allinkl_cronjobs`, `allinkl_ddns_users` and
  `allinkl_mail_filters`.
- `allinkl_subdomain`: `redirect_status`, `php_version`, `active` and the
  read-only `tls` state.
- `allinkl_mail_account`: `responder`, `state`, `allowed_clients`,
  `webmail_autologin`, `filters` and the read-only `spam_filters`.
- `allinkl_domains`: host settings, `dkim_selector` and `tls` per domain.
- Provider: `otp` / `KAS_OTP` for accounts with two-factor authentication;
  `session_lifetime` accepts up to 30000 seconds.

Changed:

- A subdomain created without `php_version` still gets the KAS default,
  which the API documents as 7.1. Set one.
- `examples/local/fakekas` and the acceptance tests share one fake KAS
  backend, `internal/fakekas`.

## v0.2.2 (2026-09-29)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.3.1. No changes to
the schemas of resources or data sources.

Changed (via kasapi v0.3):

- An update that matches the current state succeeds. KAS answers such an
  update with the fault `nothing_to_do`, which surfaced as an error.
- A subdomain that no longer exists is recognized on update and delete. KAS
  reports it as `subdomain_doenst_exist`, which was not read as "not found".
- Reads ask KAS for the one object instead of the account's full list.

## v0.2.1 (2026-09-29)

No changes to resources or data sources. This release rebuilds the provider
on patched dependencies.

Dependencies:

- Go 1.26.8, fixing three standard-library advisories present in 1.26.5
  ([GO-2026-6218](https://pkg.go.dev/vuln/GO-2026-6218) net/url,
  [GO-2026-6091](https://pkg.go.dev/vuln/GO-2026-6091) html/template,
  [GO-2026-6090](https://pkg.go.dev/vuln/GO-2026-6090) crypto/tls).
- google.golang.org/grpc 1.83.2
  ([GO-2026-6061](https://pkg.go.dev/vuln/GO-2026-6061),
  GHSA-2v4p-qf9q-27wj) and golang.org/x/text 0.41.0
  ([GO-2026-5970](https://pkg.go.dev/vuln/GO-2026-5970)). Both are indirect
  dependencies of the provider framework.
- terraform-plugin-log 0.11.0.
- GitHub Actions in CI and the release workflow are on their current major
  versions.

## v0.2.0 (2026-07-16)

Built on [kasapi](https://github.com/johnnycube/kasapi) v0.2.0.

New:

- `allinkl_mail_account.sender_aliases` — the addresses a mailbox may use in
  the FROM header when sending. KAS has no standalone alias objects: sender
  aliases are a mailbox property, receiving aliases are `allinkl_mail_forward`
  resources.

Fixed (via kasapi v0.2.0):

- Copy addresses are sent as the single comma-separated `copy_adress`
  parameter the API expects, not `copy_adress_0..N`.
- Forward targets are sent as `target_0..target_9` (0-indexed), not
  `target_1..N`, which silently dropped one of ten targets.

Dependencies:

- terraform-plugin-framework 1.19.0, -framework-validators 0.19.0,
  -go 0.31.0, -log 0.10.0, -testing 1.16.0.
- Go 1.26.5, fixing the crypto/tls Encrypted Client Hello privacy leak
  ([GO-2026-5856](https://pkg.go.dev/vuln/GO-2026-5856)) flagged by
  govulncheck.
- GitHub Actions in CI are pinned to commit digests.

## v0.1.0 (2026-06-17)

First release.

Resources:

- `allinkl_dns_record` — DNS records with full CRUD, import, and drift
  detection. `type` and `zone` force replacement.
- `allinkl_mail_account` — mailboxes with write-only password handling.
- `allinkl_mail_forward` — mail redirects with 1–10 targets.
- `allinkl_subdomain` — subdomains with a document-root path.

Data sources:

- `allinkl_dns_records` — every record of a zone.
- `allinkl_domains` — every hosted domain (read-only by design).

Tooling:

- Acceptance test suite against an in-process fake KAS server, no credentials
  required.
- DCO-based contribution policy, security policy, golangci-lint and Renovate in
  CI.

Built on the [kasapi](https://github.com/johnnycube/kasapi) library (Apache-2.0;
this provider is MPL-2.0).
