---
title: Troubleshooting the all-inkl.com provider
linkTitle: Troubleshooting
weight: 150
description: Error messages of the allinkl provider for Terraform and OpenTofu, such as kas_login_incorrect, zone_not_found and in_progress, with their causes.
---

The headings below are messages of the allinkl provider, of the KAS API behind it, and of Terraform itself. A message
that contains `kasapi:` ends with the code that KAS sent.

## Missing KAS login

The provider block has no `login` and the environment has no `KAS_LOGIN`. The same goes for `Missing KAS password`. In
CI, check that the job gets the variable; many systems withhold secrets from pull requests of forks.

## authentication failed: kas_login_incorrect

The login or the password is wrong. The provider needs the login of the KAS, a `w` and digits, and not a customer
number or a mail address. An argument in the provider block wins over the environment variable, so a forgotten `login`
there can be the cause.

## authentication failed: kas_auth_type_disabled

The account does not accept the SHA1 login. Set `auth_type = "plain"` in the provider block or `KAS_AUTH_TYPE=plain`.
See [credentials](/docs/credentials#sha1-login-and-kas_auth_type_disabled).

## kasapi: zone_not_found

```text
listing DNS records for "www.example.org": kasapi: zone_not_found
```

The login has no such zone. `zone` is the domain as it is registered, `example.org`, and the rest of the name belongs
into `name`. If the zone is right, the login belongs to another account. The data source `allinkl_domains` shows what it
sees.

During a refresh the same cause gives `DNS zone not found`. The records stay in the state, so nothing is created twice.

## kasapi: in_progress

```text
updating subdomain blog.example.org: kasapi: in_progress
```

KAS still applies the last change to this host. Wait a minute and run `tofu plan`. If an update failed, the next apply
repeats it. If the host was being created, the plan can say [is tainted, so it must be
replaced](#is-tainted-so-it-must-be-replaced); read that section before you apply.

## is tainted, so it must be replaced

```text
# allinkl_mail_account.office is tainted, so it must be replaced
Plan: 1 to add, 0 to change, 1 to destroy.
```

Creating some objects takes several calls: a mailbox gets its filters after it exists, and a subdomain is switched off
after it was created. If a later call fails, the object exists at KAS and Terraform marks it as tainted. The next apply
deletes it and creates a new one. For a mailbox that has received mail in the meantime, the mail is gone.

Keep the object instead:

```console
$ tofu untaint allinkl_mail_account.office
$ tofu plan
```

The plan now shows what is missing as an update. The `filters` of a mailbox are the exception. The provider cannot read
them, so the plan says `No changes` although they were never set. Apply once without `filters` and once with them.

## kasapi: flood_protection

The call came too early four times in a row. Something else works on the same account: another run, kascli,
external-dns, or a second `provider` block with the same login. Run them one after the other. See [flood
protection](/docs/flood-protection#two-runs-one-account).

## kasapi: certificate and key do not form a pair

```text
kasapi: certificate and key do not form a pair: tls: private key does not match public key
```

`certificate` and `private_key_wo` come from different renewals, or `certificate` starts with the intermediate
certificate. Nothing was sent to KAS.

## kasapi: certificate does not cover

```text
kasapi: certificate does not cover www.example.org: x509: certificate is valid for other.example.org, not www.example.org
```

The certificate does not name the `host`. A wildcard `*.example.org` covers `www.example.org`, but neither `example.org`
nor `a.b.example.org`.

## Mail account already exists

The address has a mailbox at KAS that is not in the state. The message names its login.
[Import it](/docs/mail#adopt-a-mailbox-that-exists).

## Missing mailbox password

Creating a mailbox needs `password_wo` or `password`. If the mailbox exists, you wanted an
[import](/docs/import) and not a new one.

## Cannot import non-existent remote object

KAS has no object with this ID for this login. Look at [the form of the ID](/docs/import#import-ids). A mailbox is
imported by `m1234567`, not by its address.

## Invalid import id

```text
Expected import id in the form <zone>/<record_id>
```

A DNS record needs the zone and the ID, `example.org/12345`. The data source `allinkl_dns_records` lists the IDs.

## Domain not found

`allinkl_domain_settings` changes domains that exist in the account, and this one does not. The provider cannot order a
domain.

## Attribute type must be a DNS record type in uppercase

Write `A` instead of `a`. KAS stores the type in uppercase.

## WriteOnly Attribute Not Allowed

`password_wo`, `http_password_wo` and `private_key_wo` need Terraform 1.11 or OpenTofu 1.11. Use a newer version, or the
argument without `_wo`, which [stores the value in the state](/docs/credentials#what-the-state-contains).

## Incorrect attribute value type

With `filters` in the message and `object required, but have string`, the configuration was written for version 0.x.
[Upgrade to 1.0](/docs/upgrade-to-1-0#rewrite-the-filters) shows the new form.

## Provider produced inconsistent result after apply

Version 1.0 is known to do this in three cases:

- A host and its certificate change in the same apply. The host is an `allinkl_subdomain` or an
  `allinkl_domain_settings`. With `host = allinkl_subdomain.www.id` it happens when the certificate is destroyed; with
  the name in quotes, also when it is installed or changed. The message names `.tls.active`, `.tls.force_https` or
  `.tls.hsts_max_age`. Run the apply again; it finishes what is missing.
- `display_name` was removed from the `responder` of an `allinkl_mail_account`. The message names
  `.responder.display_name`, and every further apply fails the same way. Put the name back, or set another one.
- `bundle` was removed from an `allinkl_tls_certificate` together with another change. The message names `.bundle`. Put
  the argument [back](/docs/tls-certificates#remove-it).

Any other case is a bug that is worth an issue.

## A password was changed and nothing happens

With a write-only argument, the plan says `No changes` until the number in `password_wo_version` changes as well.

## A plan takes minutes

That is the pause of the API, once for every object. [Flood protection](/docs/flood-protection) says what shortens it.

## Report something else

Search the [issues](https://github.com/johnnycube/terraform-provider-allinkl/issues) or open one, with the message, the
resource block and the output of `tofu version`. Take out logins, addresses and passwords first. Never attach a state.
