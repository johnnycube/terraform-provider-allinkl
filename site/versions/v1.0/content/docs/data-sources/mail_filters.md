---
# Made by site/provider-reference.py from docs/data-sources/mail_filters.md. Do not edit.
title: "allinkl_mail_filters data source"
linkTitle: "allinkl_mail_filters"
weight: 2003
description: "Attributes of allinkl_mail_filters, the Terraform data source that lists the spam and content filters a mailbox at all-inkl.com can use."
---

Reads the standard mail filters the KAS account may use. Their names go into the `filters` attribute of `allinkl_mail_account`.

Guide: [Mailboxes and forwards](/docs/mail#filters).

## Example Usage

```terraform
data "allinkl_mail_filters" "all" {}

# Filter names go into allinkl_mail_account.filters.
output "recommended_mail_filters" {
  value = [for f in data.allinkl_mail_filters.all.filters : f.name if f.recommended]
}
```

## Schema

### Read-Only

- `filters` (Attributes List) Every available filter. (see [below for nested schema](#nested-schema-for-filters))

### Nested Schema for `filters`

Read-Only:

- `name` (String) Filter identifier, as used in `allinkl_mail_account.filters`.
- `recommended` (Boolean) Whether KAS recommends the filter.
- `title` (String) Display name.
- `type` (String) Filter family; content filters take an action.
