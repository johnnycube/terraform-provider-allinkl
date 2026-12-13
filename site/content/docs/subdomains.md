---
title: Subdomains and Let's Encrypt at all-inkl.com
linkTitle: Subdomains and domains
weight: 60
description: Create all-inkl.com subdomains with Terraform or OpenTofu, set directory, redirect and PHP version, and switch on Let's Encrypt in the KAS panel.
---

`allinkl_subdomain` creates a subdomain, and `allinkl_domain_settings` changes the settings of a domain that is in the
account already. Both set the directory or the redirect, the PHP version, and whether the host is served. A Let's
Encrypt certificate is one step by hand in the KAS panel.

## Create a subdomain

```terraform
resource "allinkl_subdomain" "blog" {
  name        = "blog"
  domain      = "example.org"
  path        = "/blog/"
  php_version = "8.4"
}
```

`path` is the directory below the root of the account, with a slash at both ends. Without `path` the host serves `/`,
the root of the account, so set one.

Set `php_version` as well. Without it KAS chooses, and the documentation of its API names PHP 7.1 as the default.

`name` can contain dots: `name = "a.b"` is `a.b.example.org`. A new `name` or `domain` replaces the subdomain. The files
in its directory are no part of the resource.

## Redirect a host

With a redirect, `path` holds the target:

```terraform
resource "allinkl_subdomain" "shop" {
  name            = "shop"
  domain          = "example.org"
  path            = "https://shop.example.org"
  redirect_status = 301
}
```

KAS knows 301, 302 and 307. Set `path` together with `redirect_status`; without it the target would be `/`.

## Domains

```terraform
resource "allinkl_domain_settings" "main" {
  domain      = "example.org"
  path        = "/example.org/"
  php_version = "8.4"
}
```

The domain has to be in the account. The resource does not order it, and creating the resource needs no import: it
adopts the domain and applies what you set. Arguments that you leave out keep the value the domain has.

Destroying the resource forgets the domain and changes nothing at KAS.

To do the same for every domain of the account, start from the data source.

> [!WARNING]
> This example switches every website of the account to PHP 8.4 in one apply. An application or a plugin that does not
> run on that version stops working. Try one domain first, with `tofu apply
> -target='allinkl_domain_settings.all["example.org"]'`.

```terraform
data "allinkl_domains" "all" {}

resource "allinkl_domain_settings" "all" {
  for_each = toset(data.allinkl_domains.all.domains[*].name)

  domain      = each.value
  php_version = "8.4"
}
```

## Let's Encrypt

The KAS API has no call that requests a Let's Encrypt certificate, so the provider has none either. After the subdomain
exists, switch it on in the KAS panel: Domain → Edit → SSL protection → Let's Encrypt. KAS renews that certificate by
itself.

Do not put an `allinkl_tls_certificate` on the same host. That resource is for
[a certificate that you bring](/docs/tls-certificates).

Both resources report the state of the certificate. This output lists the subdomains that still need the switch:

```terraform
data "allinkl_subdomains" "all" {}

output "without_tls" {
  value = [
    for s in data.allinkl_subdomains.all.subdomains : s.fqdn if !s.tls.active
  ]
}
```

`tls.lets_encrypt` is `true` for a certificate from the panel, whose type KAS calls `LE90D`.

A `check` block, in Terraform since 1.5, turns that into a warning in every plan, without stopping it:

```terraform
check "blog_has_tls" {
  assert {
    condition     = allinkl_subdomain.blog.tls.active
    error_message = "Switch on Let's Encrypt for ${allinkl_subdomain.blog.id} in the KAS panel."
  }
}
```

## Subdomains and DNS records

A subdomain is a host on the web server, and a DNS record is a name in the zone. If the name points to another server,
you need only [the record](/docs/dns-zone).

While KAS applies a change to a host, the next change of it fails with
[`in_progress`](/docs/troubleshooting#kasapi-in_progress).
