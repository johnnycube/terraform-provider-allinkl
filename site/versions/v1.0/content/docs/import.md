---
title: Import all-inkl.com objects into Terraform
linkTitle: Import
weight: 40
description: The import ID of every allinkl resource and where to find it, import blocks with generated configuration, and what an import leaves out.
---

Every resource of the allinkl provider can take over an object that exists at all-inkl.com. You need its import ID, and
most IDs are the login that KAS gave the object. The import itself only reads. The apply that runs it also writes your
configuration to KAS, and an argument you left out counts as the provider's default.

> [!WARNING]
> Apply an import only when the plan ends with `0 to change`. In a test, a resource with nothing but `name` and `domain`
> turned a switched-off 301 redirect into an active host that serves `/`.

## What a missing argument resets

These settings fall back if the configuration does not have them:

| Resource | What the apply resets |
|---|---|
| {{< name allinkl_subdomain >}} | `path` to `/`, `redirect_status` to `0`, `active` to `true` |
| {{< name allinkl_mail_account >}} | removes `responder`, `copy_addresses`, `sender_aliases` and `allowed_clients`; `state` to `active`, `webmail_autologin` to `true` |
| {{< name allinkl_cronjob >}} | the five fields of the schedule to `*`, `active` to `true`, `protocol` to `https`, `mail_subject` to `default` |
| {{< name allinkl_ftp_user >}} | `path` to `/`; `read`, `write`, `list` and `virus_scan` to `true` |
| {{< name allinkl_tls_certificate >}} | `force_https` to `false`, `hsts_max_age` to `-1`, `active` to `true` |
| {{< name allinkl_database >}} | removes `allowed_hosts` |
| {{< name allinkl_ddns_user >}} | `dual_stack` to `false` |

`allinkl_domain_settings` is the exception and keeps what the domain has. The generated configuration below has every
setting in it, so its plan changes nothing.

## Import IDs

| Resource | Import ID | Where it is |
|---|---|---|
| {{< name allinkl_dns_record >}} | zone and record ID, `example.org/12345` | data source {{< name allinkl_dns_records >}} |
| {{< name allinkl_mail_account >}} | login of the mailbox, not its address: `m1234567` | KAS panel, or `kascli get mailaccounts` |
| {{< name allinkl_mail_forward >}} | source address, `sales@example.org` | KAS panel |
| {{< name allinkl_subdomain >}} | whole host name, `blog.example.org` | data source {{< name allinkl_subdomains >}} |
| {{< name allinkl_domain_settings >}} | domain, `example.org` | data source {{< name allinkl_domains >}} |
| {{< name allinkl_tls_certificate >}} | host name, `www.example.org` | data sources {{< name allinkl_domains >}}, {{< name allinkl_subdomains >}} |
| {{< name allinkl_database >}} | login, `d0123456` | data source {{< name allinkl_databases >}} |
| {{< name allinkl_ftp_user >}} | login, `f0123456` | data source {{< name allinkl_ftp_users >}} |
| {{< name allinkl_cronjob >}} | number of the job, `325208` | data source {{< name allinkl_cronjobs >}} |
| {{< name allinkl_ddns_user >}} | login, `dyn0123456` | data source {{< name allinkl_ddns_users >}} |

[kascli](https://allinkl.johanneskueber.com/kasapi/docs/hosting-objects) lists the same objects in a shell.

## Let the plan write the configuration

`import` blocks and `-generate-config-out` need Terraform 1.5; every version of OpenTofu has them. Put a block for each
object into a file. The resource does not have to exist yet:

```terraform
import {
  to = allinkl_mail_account.office
  id = "m1234567"
}

import {
  to = allinkl_database.shop
  id = "d0123456"
}

import {
  to = allinkl_cronjob.nightly
  id = "325208"
}
```

`plan` reads the objects and writes their resources into a new file:

```console
$ tofu plan -generate-config-out=generated.tf
Plan: 3 to import, 0 to add, 0 to change, 0 to destroy.
```

```terraform
resource "allinkl_database" "shop" {
  allowed_hosts       = null
  comment             = "shop"
  password            = null # sensitive
  password_wo         = null # sensitive write-only
  password_wo_version = null
}
```

Remove the lines with `null` and keep all others, since a missing one [resets the
setting](#what-a-missing-argument-resets). Move the resources where you want them, check that the plan still has `0 to
change`, and run `tofu apply`. After that you can delete the `import` blocks. The next plan says `No changes`.

For a whole zone, [generate the blocks](/docs/dns-zone#bring-in-a-zone-that-exists) as well. For a single object you can
write the resource first and run `tofu import allinkl_database.shop d0123456`. That command shows no plan, so run `tofu
plan` before the next apply.

## What an import does not bring along

The provider does not read passwords from KAS. An imported mailbox, database or login keeps the password it
has, and needs none in the configuration. If you add `password_wo` and `password_wo_version`, the next apply sets it.

The private key of a certificate is not read either. The generated `allinkl_tls_certificate` has the certificate, the
bundle, the HTTPS redirect and HSTS, and works without the key until you change something. If you replace the generated
text by `file(...)`, the plan can show a change that consists of a line break at the end. Applying it needs the key,
since KAS installs both together. For a host without a certificate, `-generate-config-out` stops with `Missing
Configuration for Required Attribute`.

KAS reports the active filters of a mailbox under other names than it accepts. They are in the read-only
`spam_filters`. If you set `filters`, the next apply replaces the whole set.

`target_ip` of a dynamic DNS login gets the address the host has at the time of the import, not the one it started with.

## Stop managing an object without deleting it

Deleting a resource block deletes the object at KAS: the mailbox with its mail, the database with its data. A `removed`
block drops it from the state instead:

```terraform
removed {
  from = allinkl_database.shop

  lifecycle {
    destroy = false
  }
}
```

Delete the resource block in the same change. This form needs Terraform 1.7 or OpenTofu 1.10. `tofu state rm
allinkl_database.shop` does the same without a plan.
