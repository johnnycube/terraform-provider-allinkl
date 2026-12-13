---
# Made by site/provider-reference.py from docs/data-sources/ftp_users.md. Do not edit.
title: "allinkl_ftp_users data source"
linkTitle: "allinkl_ftp_users"
weight: 2004
description: "Attributes of allinkl_ftp_users, the Terraform data source that lists the FTP logins of an all-inkl.com account with directory and permissions."
---

Reads all FTP logins of the KAS account, the account's own login included.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
data "allinkl_ftp_users" "all" {}

output "ftp_logins_with_write_access" {
  value = [for u in data.allinkl_ftp_users.all.users : u.login if u.write]
}
```

## Schema

### Read-Only

- `users` (Attributes List) Every FTP login of the account. (see [below for nested schema](#nested-schema-for-users))

### Nested Schema for `users`

Read-Only:

- `comment` (String) Free text describing the login.
- `list` (Boolean) May list directories.
- `login` (String) KAS login, e.g. `f0123456`.
- `main_user` (Boolean) The account's own login, which cannot be deleted.
- `path` (String) Directory the login is confined to.
- `read` (Boolean) May download files.
- `virus_scan` (Boolean) Uploads are scanned with ClamAV.
- `write` (Boolean) May upload, change and delete files.
