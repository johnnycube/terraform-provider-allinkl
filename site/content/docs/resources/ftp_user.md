---
# Made by site/provider-reference.py from docs/resources/ftp_user.md. Do not edit.
title: "allinkl_ftp_user resource"
linkTitle: "allinkl_ftp_user"
weight: 1006
description: "Arguments and import ID of allinkl_ftp_user, the Terraform resource for an additional FTP login at all-inkl.com: directory, permissions, password."
---

Manages an additional FTP login of the all-inkl.com (KAS) account. The account's own login is not manageable.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
# A login that may read and list the access logs, nothing else.
resource "allinkl_ftp_user" "logs" {
  path                = "/logs/"
  comment             = "log reader"
  password_wo         = var.ftp_password
  password_wo_version = 1 # bump after changing the variable
  write               = false
}
```

## Schema

### Required

- `comment` (String) Free text describing the login. KAS requires one.

### Optional

> [!NOTE]
> [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `list` (Boolean) May list directories. Default: `true`.
- `password` (String, Sensitive) FTP password. Stored in the plan and state; works with any Terraform or OpenTofu version, prefer `password_wo` where available. Not read back from KAS, so drift is not detectable; changing the value sends it. Conflicts with `password_wo`. At least 8 characters.
- `password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) FTP password. Write-only: sent to KAS and never stored in the plan or state, so it can come from an ephemeral resource. Sent on create and whenever `password_wo_version` changes; a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11. Creating the resource needs `password_wo` or `password`; an import needs neither, and without one KAS keeps the value it has. At least 8 characters.
- `password_wo_version` (Number) Any number; changing it sends `password_wo` to KAS again. Bump it to rotate the value.
- `path` (String) Directory the login is confined to, relative to the account root. Default: `/`.
- `read` (Boolean) May download files. Default: `true`.
- `virus_scan` (Boolean) Scan uploads with ClamAV. Default: `true`.
- `write` (Boolean) May upload, change and delete files. Default: `true`.

### Read-Only

- `id` (String) KAS-assigned login, e.g. `f0123456`.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import allinkl_ftp_user.logs f0123456
```
