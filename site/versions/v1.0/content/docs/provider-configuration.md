---
# Made by site/provider-reference.py from docs/index.md. Do not edit.
title: "Provider configuration"
weight: 90
description: "Every argument of the allinkl provider block with its environment variable and default: login, password, auth_type, otp and session_lifetime."
---

Manages all-inkl.com (KAS) hosting resources through the KAS SOAP API: DNS
records, mailboxes and forwards, domain and subdomain settings, TLS
certificates, FTP logins, databases, cronjobs and dynamic DNS logins, with
read-only data sources for the account's objects.

> [!IMPORTANT]
> **Unofficial.** Not affiliated with, endorsed by, or supported by
> all-inkl.com (Neue Medien Münnich GmbH). "all-inkl" and "KAS" name the service
> this talks to, nothing more.

## Example Usage

```terraform
provider "allinkl" {
  # or set KAS_LOGIN / KAS_PASSWORD environment variables
  login    = "w0123456"
  password = var.kas_password
}
```

The KAS API enforces flood protection between requests; the provider serializes
calls and honors the announced delays, so large plans apply slowly by design.

## Schema

### Optional

- `auth_type` (String) How credentials are sent when creating the API session: `sha1` (default) or `plain`. Can also be set via `KAS_AUTH_TYPE`.
- `login` (String) KAS login (e.g. `w0123456`). Can also be set via the `KAS_LOGIN` environment variable.
- `otp` (String, Sensitive) One-time PIN for a KAS account with two-factor authentication. Can also be set via `KAS_OTP`. A PIN is valid for one login, so this suits a single run; an unattended pipeline needs an account without two-factor authentication.
- `password` (String, Sensitive) KAS account or API password. Can also be set via the `KAS_PASSWORD` environment variable.
- `session_lifetime` (Number) API session lifetime in seconds, 1-30000. Left unset, the `KAS_SESSION_LIFETIME` environment variable applies, and without it 1800.

## Two-factor authentication

A PIN serves one login, and `tofu apply` logs in twice: once for the plan and once for the changes. So a PIN in `otp`
suits a run of `tofu plan -out` or of `tofu apply` with a saved plan, and not a plain `tofu apply`. See
[two-factor authentication](/docs/credentials#two-factor-authentication).

## Endpoints

Two environment variables that have no argument send the provider to another API than the one of all-inkl.com. They are
there for tests against a simulated API:

| Variable | Replaces |
|---|---|
| `KAS_AUTH_ENDPOINT` | the address of the login |
| `KAS_API_ENDPOINT` | the address of all other calls |

> [!WARNING]
> The host in `KAS_AUTH_ENDPOINT` receives the login and the password or its digest. The one in `KAS_API_ENDPOINT`
> receives every password and private key that a resource sets. Do not set them in a shell or a CI job that works on a
> real account. The provider accepts `https` addresses, and `http` on the loopback interface only.

More about the login: [Credentials and state](/docs/credentials). Why calls wait:
[Flood protection](/docs/flood-protection).
