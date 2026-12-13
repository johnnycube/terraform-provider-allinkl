---
# Made by site/provider-reference.py from docs/resources/tls_certificate.md. Do not edit.
title: "allinkl_tls_certificate resource"
linkTitle: "allinkl_tls_certificate"
weight: 1005
description: "Arguments of allinkl_tls_certificate, the Terraform resource that installs your own certificate on an all-inkl.com host, with HTTPS redirect and HSTS."
---

Installs a TLS certificate on a domain or subdomain hosted at all-inkl.com (KAS) and sets the HTTPS redirect and HSTS. The certificate is one you bring, for example from an ACME client that solved the DNS-01 challenge with `allinkl_dns_record`. The KAS API cannot request a Let's Encrypt certificate; that switch exists in the KAS panel only. Destroying the resource deactivates the certificate; KAS keeps it stored.

Guide: [Install a TLS certificate](/docs/tls-certificates).

## Example Usage

```terraform
# A certificate obtained elsewhere, for example by an ACME client that solved
# the DNS-01 challenge through allinkl_dns_record. The key is write-only; a
# new certificate takes the configured key along, and a changed key alone
# needs a version bump.
resource "allinkl_tls_certificate" "www" {
  host                   = "www.example.org"
  certificate            = file("${path.module}/certs/www.example.org.crt")
  private_key_wo         = file("${path.module}/certs/www.example.org.key")
  private_key_wo_version = 1
  bundle                 = file("${path.module}/certs/chain.pem")
  force_https            = true
  hsts_max_age           = 31536000
}
```

## Schema

### Required

- `certificate` (String) PEM-encoded certificate. It must name the host.
- `host` (String) Domain or subdomain the certificate is installed on. Changing it forces a new resource.

### Optional

> [!NOTE]
> [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `active` (Boolean) Whether the certificate is served. Default: `true`.
- `bundle` (String) PEM-encoded intermediate certificates.
- `csr` (String) PEM-encoded signing request. KAS stores it; it does not affect the served certificate.
- `force_https` (Boolean) Redirect HTTP requests to HTTPS with a 301. Default: `false`.
- `hsts_max_age` (Number) Strict-Transport-Security max-age in seconds; `-1` turns HSTS off. Default: `-1`.
- `private_key` (String, Sensitive) PEM-encoded private key of the certificate. Stored in the plan and state; works with any Terraform or OpenTofu version, prefer `private_key_wo` where available. Not read back from KAS, so drift is not detectable; changing the value sends it. Conflicts with `private_key_wo`.
- `private_key_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) PEM-encoded private key of the certificate. Write-only: sent to KAS and never stored in the plan or state, so it can come from an ephemeral resource. Sent on create and whenever `private_key_wo_version` changes; a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11. Creating the resource needs `private_key_wo` or `private_key`; an import needs neither, and without one KAS keeps the value it has.
- `private_key_wo_version` (Number) Any number; changing it sends `private_key_wo` to KAS again. Bump it to rotate the value.

### Read-Only

- `id` (String) The host name.
- `lets_encrypt` (Boolean) Whether KAS reports a Let's Encrypt certificate issued through the panel. `true` means the panel took over the host.
- `type` (String) Certificate type as KAS names it.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
# KAS returns the certificate but never the key; without a key in the
# configuration the installed pair stays as it is.
terraform import allinkl_tls_certificate.www www.example.org
```
