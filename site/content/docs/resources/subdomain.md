---
# Made by site/provider-reference.py from docs/resources/subdomain.md. Do not edit.
title: "allinkl_subdomain resource"
linkTitle: "allinkl_subdomain"
weight: 1003
description: "Arguments of allinkl_subdomain, the Terraform resource for a subdomain at all-inkl.com: document root or redirect, PHP version, TLS state, import ID."
---

Manages a subdomain at all-inkl.com (KAS): its document root or redirect, PHP version and activation.

Guide: [Subdomains, PHP and Let's Encrypt](/docs/subdomains).

## Example Usage

```terraform
resource "allinkl_subdomain" "blog" {
  name        = "blog"
  domain      = "example.org"
  path        = "/blog/"
  php_version = "8.4"
}

# A subdomain that redirects: the path holds the target URL.
resource "allinkl_subdomain" "shop" {
  name            = "shop"
  domain          = "example.org"
  path            = "https://shop.example.net"
  redirect_status = 301
}
```

## Schema

### Required

- `domain` (String) Parent domain hosted in the KAS account. Changing it forces a new subdomain.
- `name` (String) Subdomain label, e.g. `blog`. Changing it forces a new subdomain.

### Optional

- `active` (Boolean) Whether the host is served. KAS creates every subdomain active; `false` is applied right after creation. Default: `true`.
- `path` (String) Document root path relative to the account root, e.g. `/blog/`, or the redirect target URL when `redirect_status` is set. Default: `/`.
- `php_version` (String) PHP version the host runs, e.g. `8.4`. Left unset, KAS chooses; the API documents 7.1 as its default.
- `redirect_status` (Number) Redirect status: `0` (no redirect), `301`, `302` or `307`. With a redirect, `path` holds the target URL. Default: `0`.

### Read-Only

- `id` (String) Full host name (`name.domain`).
- `tls` (Attributes) TLS state of the host, as KAS reports it. Managed with `allinkl_tls_certificate`. (see [below for nested schema](#nested-schema-for-tls))

### Nested Schema for `tls`

Read-Only:

- `active` (Boolean) Whether the certificate is served.
- `force_https` (Boolean) Whether HTTP requests are redirected to HTTPS.
- `hsts_max_age` (Number) HSTS max-age in seconds; `-1` when HSTS is off.
- `lets_encrypt` (Boolean) Whether the certificate was issued by Let's Encrypt through the KAS panel.
- `type` (String) Certificate type as KAS names it; `LE90D` is a Let's Encrypt certificate issued through the panel.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
# The full host name; the longest domain of the account that ends it becomes
# `domain`, so a.b.example.org imports as name "a.b" in example.org.
terraform import allinkl_subdomain.blog blog.example.org
```
