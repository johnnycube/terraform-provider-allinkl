---
title: Mailboxes and forwards at all-inkl.com
linkTitle: Mailboxes and forwards
weight: 50
description: Create mailboxes and forwards at all-inkl.com with Terraform or OpenTofu, rotate passwords, set filters and an autoresponder, adopt mailboxes.
---

`allinkl_mail_account` creates a mailbox, and `allinkl_mail_forward` sends the mail of an address on to others. The
domain has to exist in the KAS account already.

## Create a mailbox

```terraform
variable "info_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "allinkl_mail_account" "info" {
  local_part          = "info"
  domain              = "example.org"
  password_wo         = var.info_password
  password_wo_version = 1

  lifecycle {
    prevent_destroy = true
  }
}

output "info_login" {
  value = allinkl_mail_account.info.id
}
```

KAS gives the mailbox a login such as `m1234567`. That is the `id` of the resource and the user name for IMAP and SMTP.

`password_wo` goes to KAS and not into the state. It needs Terraform or OpenTofu 1.11; with an older version, use
`password` and read [what the state contains](/docs/credentials#what-the-state-contains). A password has eight
characters or more.

A mailbox that is destroyed takes its mail with it. `prevent_destroy` makes `tofu destroy` and a replacement fail. It
does not help when you delete the whole block, since the setting goes with it. `local_part` and `domain` cannot change
in place, so a new address means a new, empty mailbox.

The examples from here on leave out the password of the mailbox where it does not matter. Creating one needs it.

## Change the password

Set the new value and raise the number:

```terraform
resource "allinkl_mail_account" "info" {
  local_part          = "info"
  domain              = "example.org"
  password_wo         = var.info_password
  password_wo_version = 2
}
```

A new value alone does nothing, because the provider has nothing to compare it with.

`ephemeral "random_password"` can supply the value, but it makes a new one in every run and stores none. Write it to a
password store in the same apply, or nobody knows it afterwards.

## Forward an address

```terraform
resource "allinkl_mail_forward" "sales" {
  local_part = "sales"
  domain     = "example.org"
  targets    = ["alice@example.org", "bob@example.net"]
}
```

A forward has one to ten targets. It is also how a mailbox receives mail under a second address, since KAS has no alias
objects: create a forward from `contact@example.org` to `info@example.org`.

`sender_aliases` is about the other direction. It lists the addresses that the mailbox may send from:

```terraform
resource "allinkl_mail_account" "info" {
  local_part     = "info"
  domain         = "example.org"
  sender_aliases = ["contact@example.org"]
}

resource "allinkl_mail_forward" "contact" {
  local_part = "contact"
  domain     = "example.org"
  targets    = ["info@example.org"]
}
```

Write the target as text. If you take it from `allinkl_mail_account.info.address`, every change to the mailbox also
shows the forward as changed, because that attribute is `(known after apply)` during an update.

`copy_addresses` on a mailbox sends a copy of every incoming mail to other addresses and keeps the original.

## Filters

The data source lists the filters that the account offers:

```terraform
data "allinkl_mail_filters" "all" {}

output "mail_filters" {
  value = {
    for f in data.allinkl_mail_filters.all.filters : f.name => "${f.title} (${f.type})"
  }
}
```

Use these names. A content filter also takes an `action`, which is `delete`, `mark`, `move` or `forward`, and the last
two need a `target`:

```terraform
resource "allinkl_mail_account" "info" {
  local_part = "info"
  domain     = "example.org"

  filters = [
    { name = "rspamd" },
    { name = "spamc_move", action = "move", target = "Junk" },
  ]
}
```

A filter changed in the KAS panel does not show up in a plan. KAS reports the active filters under names that differ
from those it accepts, and the provider shows them as `spam_filters` without comparing. The next change of `filters`
sets the whole list.

## Out of office

```terraform
resource "allinkl_mail_account" "office" {
  local_part = "office"
  domain     = "example.org"

  responder = {
    text  = "The office is closed until 4 January."
    start = "2026-12-24T00:00:00+01:00"
    end   = "2027-01-04T00:00:00+01:00"
  }
}
```

Give both times or neither. Without them the reply goes out until you remove the block.

## Limit or close a mailbox

`allowed_clients` restricts access to addresses, networks and `webmail`. Without it there is no restriction.

`state = "receive_disabled"` rejects new mail and leaves the old mail readable. `state = "forbidden"` blocks both. Use
it to close a mailbox and keep what is in it.

## Adopt a mailbox that exists

Creating an address that is taken fails, and the message has the login you need:

```text
Error: Mail account already exists

A mailbox for office@example.org already exists at KAS (login m1234567).
Import it instead of creating it:

  terraform import allinkl_mail_account.<name> m1234567
```

Import it by that login. The address is not accepted:

```terraform
import {
  to = allinkl_mail_account.office
  id = "m1234567"
}

resource "allinkl_mail_account" "office" {
  local_part = "office"
  domain     = "example.org"
}
```

The mailbox keeps its password. Arguments that you leave out do not keep their value, though. With the short resource
above, the apply

- removes the autoresponder, `copy_addresses`, `sender_aliases` and `allowed_clients`, so a mailbox that was open to
  some networks only is open to all,
- sets a mailbox that is `forbidden` to `active`,
- switches `webmail_autologin` on.

The plan shows each of them. Copy the values into the resource until it ends with `0 to change`, or [let the plan write
the configuration](/docs/import#let-the-plan-write-the-configuration).
