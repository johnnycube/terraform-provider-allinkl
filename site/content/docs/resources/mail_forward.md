---
# Made by site/provider-reference.py from docs/resources/mail_forward.md. Do not edit.
title: "allinkl_mail_forward resource"
linkTitle: "allinkl_mail_forward"
weight: 1002
description: "Arguments and import ID of allinkl_mail_forward, the Terraform resource that forwards a mail address at all-inkl.com to one to ten others."
---

Manages a mail forward (redirect) at all-inkl.com (KAS). The source address must not collide with an existing mailbox.

Guide: [Mailboxes and forwards](/docs/mail).

## Example Usage

```terraform
resource "allinkl_mail_forward" "sales" {
  local_part = "sales"
  domain     = "example.org"
  targets    = ["alice@example.net", "bob@example.net"]
}
```

## Schema

### Required

- `domain` (String) Domain part of the source address. Changing it forces a new forward.
- `local_part` (String) Part of the source address before the `@`. Changing it forces a new forward.
- `targets` (Set of String) Destination addresses (1-10).

### Read-Only

- `id` (String) The source address (`local_part@domain`).

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import allinkl_mail_forward.sales sales@example.org
```
