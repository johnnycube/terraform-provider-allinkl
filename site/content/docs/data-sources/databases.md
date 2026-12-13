---
# Made by site/provider-reference.py from docs/data-sources/databases.md. Do not edit.
title: "allinkl_databases data source"
linkTitle: "allinkl_databases"
weight: 2005
description: "Attributes of allinkl_databases, the Terraform data source that lists the MySQL databases of an all-inkl.com account with comment and allowed hosts."
---

Reads all MySQL databases of the KAS account.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
data "allinkl_databases" "all" {}

output "database_names" {
  value = data.allinkl_databases.all.databases[*].name
}
```

## Schema

### Read-Only

- `databases` (Attributes List) Every database of the account. (see [below for nested schema](#nested-schema-for-databases))

### Nested Schema for `databases`

Read-Only:

- `allowed_hosts` (Set of String) Allowed hosts as KAS lists them, localhost included.
- `comment` (String) Free text describing the database.
- `login` (String) Database user; the same as the name.
- `name` (String) Database name.
- `used_space` (Number) Size of the database as KAS reports it.
