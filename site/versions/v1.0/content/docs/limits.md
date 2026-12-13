---
title: What the all-inkl.com provider cannot do
linkTitle: Limits
weight: 130
description: "Limits of terraform-provider-allinkl and the KAS API: no Let's Encrypt, no TTL, no domain registration, and no view of changed passwords."
---

Some things are impossible with terraform-provider-allinkl because the KAS API has no call for them, and others because
the provider has no resource. Version {{< version >}} has these limits.

## The API has no call for it

| What | Instead |
|---|---|
| request a Let's Encrypt certificate | [the KAS panel](/docs/subdomains#lets-encrypt) |
| set the TTL of a DNS record | nothing; KAS decides |
| change the type of a DNS record | the provider deletes the record and creates a new one |
| delete an installed certificate | it can be [deactivated](/docs/tls-certificates#remove-it) |
| redirect with 308 | 301, 302 or 307 |
| mail alias as an object of its own | [a forward to the mailbox](/docs/mail#forward-an-address) |

## The provider has no resource for it

Ordering and deleting domains is left out on purpose, because a mistake there costs a registration. Mailing lists,
network drives, directory protection and subaccounts have no resource.

[kascli](https://allinkl.johanneskueber.com/kasapi/docs/raw-actions) can call every action of the API, including these.

## Changes it does not see

A plan compares the state with what the provider reads from KAS. It does not read

- passwords of mailboxes, databases, FTP and dynamic DNS logins, and of the URL of a cronjob,
- the private key and the signing request of a certificate,
- the `filters` of a mailbox, which `spam_filters` shows under the names of KAS.

Change these in Terraform only, or the panel and the configuration drift apart without a sign.

Objects that are not in the configuration are invisible as well. [A comparison with the data
source](/docs/dns-zone#what-the-provider-does-not-notice) finds extra DNS records.

## Not confirmed on a live account

The login with a one-time PIN follows the documentation of the API. No account with two-factor authentication was
available to test it.

The examples on this site ran against a simulated KAS API with OpenTofu 1.13, and the first steps and the imports with
Terraform 1.17 too. If the real one behaves differently, please
[open an issue](https://github.com/johnnycube/terraform-provider-allinkl/issues).
