---
# Made by site/provider-reference.py from docs/resources/mail_account.md. Do not edit.
title: "allinkl_mail_account resource"
linkTitle: "allinkl_mail_account"
weight: 1001
description: "Arguments of allinkl_mail_account, the Terraform resource for a mailbox at all-inkl.com: password, spam filters, autoresponder, aliases and import ID."
---

Manages a mailbox hosted at all-inkl.com (KAS).

Guide: [Mailboxes and forwards](/docs/mail).

> [!IMPORTANT]
> **Passwords.** Two arguments set the mailbox password; use one of them.
> `password_wo` is sent to KAS and never stored in the plan or state, so it can
> come from a variable, a secret store or an ephemeral resource. It needs
> Terraform 1.11 or OpenTofu 1.11, and because KAS cannot report a password, a
> new value takes effect only when `password_wo_version` changes. `password`
> works with any Terraform or OpenTofu version and applies a changed value
> directly, but the value is stored in the plan and state. Prefer `password_wo`
> when your tooling supports it; choose `password` for older tooling or when
> your state is encrypted and you accept the trade-off. Creating a mailbox needs
> one of them; an imported mailbox needs neither, and without one its KAS
> password stays as it is. Provider 0.5.0 upgrades older state by dropping the
> stored password; a configuration that still sets `password` shows one
> in-place update that sets the same value again.

> [!IMPORTANT]
> **`filters` is not read back.** KAS accepts filters under the names
> `allinkl_mail_filters` lists, but reports the active ones under different
> names, which `spam_filters` shows. A filter changed in the KAS panel is
> therefore not detected as drift; the next change to `filters` sets the
> whole set again. Provider 1.0.0 turned the former strings `name:action` into
> objects; the state upgrade converts them, the configuration needs the same
> rewrite (see [Upgrade to 1.0](/docs/upgrade-to-1-0#rewrite-the-filters)).

## Example Usage

```terraform
# A generated password that never reaches the plan or state: the ephemeral
# resource feeds password_wo, and the same value can go to a secret store
# through another write-only attribute in the same apply.
ephemeral "random_password" "info" {
  length = 32
}

resource "allinkl_mail_account" "info" {
  local_part          = "info"
  domain              = "example.org"
  password_wo         = ephemeral.random_password.info.result
  password_wo_version = 1 # bump to rotate
  copy_addresses      = ["archive@example.net"]

  # Addresses this mailbox may send from. Receiving under an alias
  # is a separate allinkl_mail_forward.
  sender_aliases = ["contact@example.org"]

  # Standard filters: names from data.allinkl_mail_filters; content
  # filters take an action, move and forward a target.
  filters = [
    { name = "rspamd" },
    { name = "spamc_move", action = "move", target = "Junk" },
  ]
}

# An existing mailbox adopted without its password: KAS keeps the password it
# has. Only the office network and webmail may access it, with an
# out-of-office reply for a fixed window.
import {
  to = allinkl_mail_account.office
  id = "m1234567"
}

resource "allinkl_mail_account" "office" {
  local_part      = "office"
  domain          = "example.org"
  allowed_clients = ["203.0.113.0/24", "webmail"]

  responder = {
    text  = "The office is closed until 4 January."
    start = "2026-12-24T00:00:00+01:00"
    end   = "2027-01-04T00:00:00+01:00"
  }
}

# A password you choose, e.g. from terraform.tfvars, still write-only.
variable "sales_password" {
  type      = string
  sensitive = true
  ephemeral = true # or the value is in a saved plan
}

resource "allinkl_mail_account" "sales" {
  local_part          = "sales"
  domain              = "example.org"
  password_wo         = var.sales_password
  password_wo_version = 1 # bump after changing the variable
}

# The same with password, for Terraform/OpenTofu before 1.11. The value is
# stored in the plan and state.
variable "support_password" {
  type      = string
  sensitive = true
}

resource "allinkl_mail_account" "support" {
  local_part = "support"
  domain     = "example.org"
  password   = var.support_password
}
```

## Schema

### Required

- `domain` (String) Domain part of the address. Must be hosted in the KAS account. Changing it forces a new mailbox.
- `local_part` (String) Part of the address before the `@`. Changing it forces a new mailbox.

### Optional

> [!NOTE]
> [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `allowed_clients` (Set of String) Clients allowed to access the mailbox: IP addresses, CIDR networks or `webmail`. Unset means unrestricted.
- `copy_addresses` (Set of String) Addresses that receive a copy of every incoming mail. At most 10 addresses.
- `filters` (Attributes Set) Standard filters of the mailbox; `allinkl_mail_filters` lists the names. Not read back from KAS: KAS reports active filters under other names, see `spam_filters`, so a change at KAS is not detected. (see [below for nested schema](#nested-schema-for-filters))
- `password` (String, Sensitive) Mailbox password, stored in the plan and state. Works with any Terraform or OpenTofu version; prefer `password_wo` where available. KAS never returns passwords, so drift is not detectable; changing the value updates it. Conflicts with `password_wo`. At least 8 characters.
- `password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Mailbox password, write-only: it is sent to KAS and never stored in the plan or state, so it can come from an ephemeral resource. Used on create and whenever `password_wo_version` changes; a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11. At least 8 characters.
- `password_wo_version` (Number) Any number; changing it sends `password_wo` to KAS again. Bump it to rotate the password.
- `responder` (Attributes) Autoresponder. Present turns it on; absent turns it off. (see [below for nested schema](#nested-schema-for-responder))
- `sender_aliases` (Set of String) Addresses the mailbox may use in the FROM header when sending. Aliases only affect sending; to receive mail under an alias, create an `allinkl_mail_forward` pointing at this mailbox instead.
- `state` (String) `active` (default), `receive_disabled` (rejects new mail, stored mail stays retrievable) or `forbidden` (rejects mail and blocks retrieval).
- `webmail_autologin` (Boolean) Whether the KAS panel may open webmail without the mailbox password. Default: `true`.

### Read-Only

- `address` (String) Full primary address (`local_part@domain`).
- `id` (String) KAS-assigned mail login, e.g. `m1234567`.
- `spam_filters` (List of String) Filters active on the mailbox, as KAS names them.

### Nested Schema for `filters`

Required:

- `name` (String) Filter name as `allinkl_mail_filters` lists it.

Optional:

- `action` (String) What a content filter does with a match: `delete`, `mark`, `move` (into the folder `target`) or `forward` (to the address `target`). Other filters take none.
- `target` (String) Folder for `move`, address for `forward`.


### Nested Schema for `responder`

Required:

- `text` (String) Reply text.

Optional:

- `content_type` (String) `text` (default) or `html`.
- `display_name` (String) Sender name shown on the reply.
- `end` (String) End of the responder window, RFC 3339.
- `start` (String) Start of the responder window, RFC 3339. Set `start` and `end` together.

## Import

Import is supported using the following syntax:

```shell
terraform import allinkl_mail_account.info m1234567
```
