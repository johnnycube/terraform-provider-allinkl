---
# Made by site/provider-reference.py from docs/data-sources/subdomains.md. Do not edit.
title: "allinkl_subdomains data source"
linkTitle: "allinkl_subdomains"
weight: 2002
description: "Attributes of allinkl_subdomains, the Terraform data source that lists the subdomains of an all-inkl.com account with path, PHP version and TLS state."
---

Reads all subdomains of the KAS account with their host settings.

Guide: [Subdomains, PHP and Let's Encrypt](/docs/subdomains).

## Example Usage

```terraform
data "allinkl_subdomains" "all" {}

output "subdomains_without_tls" {
  value = [for s in data.allinkl_subdomains.all.subdomains : s.fqdn if !s.tls.active]
}
```

## Schema

### Read-Only

- `subdomains` (Attributes List) Every subdomain of the account. (see [below for nested schema](#nested-schema-for-subdomains))

### Nested Schema for `subdomains`

Read-Only:

- `active` (Boolean) Whether the host is served.
- `fqdn` (String) Full host name.
- `path` (String) Document root path, or the redirect target.
- `php_version` (String) PHP version the host runs.
- `redirect_status` (Number) Redirect status: 0, 301, 302 or 307.
- `tls` (Attributes) TLS state of the host, as KAS reports it. (see [below for nested schema](#nested-schema-for-subdomainstls))

### Nested Schema for `subdomains.tls`

Read-Only:

- `active` (Boolean) Whether the certificate is served.
- `force_https` (Boolean) Whether HTTP requests are redirected to HTTPS.
- `hsts_max_age` (Number) HSTS max-age in seconds; `-1` when HSTS is off.
- `lets_encrypt` (Boolean) Whether the certificate was issued by Let's Encrypt through the KAS panel.
- `type` (String) Certificate type as KAS names it; `LE90D` is a Let's Encrypt certificate issued through the panel.
