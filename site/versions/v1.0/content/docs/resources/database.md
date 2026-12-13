---
# Made by site/provider-reference.py from docs/resources/database.md. Do not edit.
title: "allinkl_database resource"
linkTitle: "allinkl_database"
weight: 1007
description: "Arguments and import ID of allinkl_database, the Terraform resource for a MySQL database at all-inkl.com: password, comment and allowed hosts."
---

Manages a MySQL database of the all-inkl.com (KAS) account. KAS assigns name and login; they are identical. Destroying the resource deletes the database with its data.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
resource "allinkl_database" "shop" {
  comment             = "shop"
  password_wo         = var.database_password
  password_wo_version = 1 # bump after changing the variable
  allowed_hosts       = ["203.0.113.7"]
}

output "shop_database" {
  value = allinkl_database.shop.name
}
```

## Schema

### Required

- `comment` (String) Free text describing the database. KAS requires one.

### Optional

> [!NOTE]
> [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `allowed_hosts` (Set of String) Hosts allowed to connect from outside: IP addresses or CIDR networks. Unset keeps the database reachable from the hosting environment only; `localhost`, which KAS lists on its own, is not part of the attribute.
- `password` (String, Sensitive) Password of the database user. Stored in the plan and state; works with any Terraform or OpenTofu version, prefer `password_wo` where available. Not read back from KAS, so drift is not detectable; changing the value sends it. Conflicts with `password_wo`. At least 8 characters.
- `password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Password of the database user. Write-only: sent to KAS and never stored in the plan or state, so it can come from an ephemeral resource. Sent on create and whenever `password_wo_version` changes; a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11. Creating the resource needs `password_wo` or `password`; an import needs neither, and without one KAS keeps the value it has. At least 8 characters.
- `password_wo_version` (Number) Any number; changing it sends `password_wo` to KAS again. Bump it to rotate the value.

### Read-Only

- `id` (String) KAS-assigned login, e.g. `d0123456`.
- `name` (String) Database name; the same as the login.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import allinkl_database.shop d0123456
```
