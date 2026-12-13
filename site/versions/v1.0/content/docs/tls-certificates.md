---
title: Install your own certificate at all-inkl.com
linkTitle: TLS certificates
weight: 70
description: Install your own TLS certificate on an all-inkl.com host with Terraform or OpenTofu, renew it, force HTTPS, and keep the key out of the state.
---

`allinkl_tls_certificate` installs a certificate that you bring on a domain or subdomain at all-inkl.com. For the free
certificate of Let's Encrypt that KAS renews itself, you do not need it;
[switch that on in the panel](/docs/subdomains#lets-encrypt).

## Install a certificate

```terraform
resource "allinkl_subdomain" "www" {
  name        = "www"
  domain      = "example.org"
  path        = "/example.org/"
  php_version = "8.4"
}

resource "allinkl_tls_certificate" "www" {
  host                   = allinkl_subdomain.www.id
  certificate            = file("${path.module}/certs/www.example.org.crt")
  bundle                 = file("${path.module}/certs/chain.pem")
  private_key_wo         = file("${path.module}/certs/www.example.org.key")
  private_key_wo_version = 1
  force_https            = true
  hsts_max_age           = 31536000
}
```

All three files are PEM. `certificate` is the one for the host and `bundle` the intermediate certificates. An ACME
client such as certbot calls them `cert.pem` and `chain.pem`.

`host = allinkl_subdomain.www.id` makes Terraform create the subdomain first.

The provider looks at the files before it sends them. Certificate and key have to belong together, and the certificate
has to name the host. The [error messages](/docs/troubleshooting#kasapi-certificate-and-key-do-not-form-a-pair) say
which of the two is wrong.

`private_key_wo` needs Terraform or OpenTofu 1.11 and keeps the key out of the plan and the state. `private_key` works
with older versions and stores the key in both. Keep the key file itself out of the repository.

## Renew it

Replace the files and apply. A new certificate takes the key from the configuration along, so `private_key_wo_version`
stays as it is:

```console
$ tofu apply
  # allinkl_tls_certificate.www will be updated in-place
Plan: 0 to add, 1 to change, 0 to destroy.
```

Nothing renews the certificate by itself. A certificate that runs for 90 days needs an apply in every one of these
periods, from CI or a timer. With a [certbot hook and kascli](https://allinkl.johanneskueber.com/kasapi/docs/tls) the
renewal can do it without Terraform.

## HTTPS redirect and HSTS

`force_https = true` answers HTTP requests with a 301. `hsts_max_age` is in seconds, and `-1`, the default, means off.

Start HSTS with a small value such as 300. A browser that has seen the header refuses plain HTTP until the time is over,
also after you turned it off here.

## Remove it

Destroying the resource deactivates the certificate and sends nothing else. The HTTPS redirect and HSTS stay as they are
in KAS, so visitors can end up at an HTTPS address without your certificate. Switch both off first:

1. Set `force_https = false` and `hsts_max_age = -1`, and apply.
2. Wait until the old `hsts_max_age` is over if browsers have to reach the host without HTTPS.
3. Delete the resource and apply.

This was tested against a simulated API; what the web server of KAS does with a redirect that is left over was not.

KAS keeps the certificate stored, because its API has no call that deletes one. `active = false` deactivates it as well
and leaves the resource in place.

Two things do not work in version 1.0:

- **Removing `bundle`.** Once it was set, the argument can change but not go away: the plan shows the same difference
  again and again. Set it to the new chain, or destroy the resource and create it without.
- **Changing a host and destroying its certificate in the same apply.** If its `allinkl_subdomain` or
  `allinkl_domain_settings` changes as well, the apply can end with [Provider produced inconsistent result after
  apply](/docs/troubleshooting#provider-produced-inconsistent-result-after-apply). With the host name in quotes instead
  of a reference, installing or changing the certificate can do the same. Run the apply again.
