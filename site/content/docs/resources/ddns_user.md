---
# Made by site/provider-reference.py from docs/resources/ddns_user.md. Do not edit.
title: "allinkl_ddns_user resource"
linkTitle: "allinkl_ddns_user"
weight: 1009
description: "Arguments and import ID of allinkl_ddns_user, the Terraform resource for a dynamic DNS login at all-inkl.com that a router keeps up to date."
---

Manages a dynamic DNS login of the all-inkl.com (KAS) account: one host name that a router or script keeps pointed at its current address with the login and password.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
# home.example.org follows the address a router reports with this login.
resource "allinkl_ddns_user" "home" {
  zone                = "example.org"
  label               = "home"
  comment             = "at home"
  password_wo         = var.ddns_password
  password_wo_version = 1
  target_ip           = "203.0.113.4" # initial address, used on create
  dual_stack          = true
}
```

## Schema

### Required

- `comment` (String) Free text describing the login. KAS requires one.
- `label` (String) Host label inside the zone, e.g. `home`. Changing it forces a new login.
- `zone` (String) Zone of the host, e.g. `example.org`. Changing it forces a new login.

### Optional

> [!NOTE]
> [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `dual_stack` (Boolean) Let the host carry an A and an AAAA record. Default: `false`.
- `password` (String, Sensitive) Password the DDNS client authenticates with. Stored in the plan and state; works with any Terraform or OpenTofu version, prefer `password_wo` where available. Not read back from KAS, so drift is not detectable; changing the value sends it. Conflicts with `password_wo`. At least 8 characters.
- `password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Password the DDNS client authenticates with. Write-only: sent to KAS and never stored in the plan or state, so it can come from an ephemeral resource. Sent on create and whenever `password_wo_version` changes; a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11. Creating the resource needs `password_wo` or `password`; an import needs neither, and without one KAS keeps the value it has. At least 8 characters.
- `password_wo_version` (Number) Any number; changing it sends `password_wo` to KAS again. Bump it to rotate the value.
- `target_ip` (String) Initial IPv4 address of the host, used on create; creating a login needs it. The DDNS client moves the address afterwards, so the attribute is not refreshed from KAS and a change only updates the state; `current_ip` holds the live value. An import takes the live address.

### Read-Only

- `current_ip` (String) IPv4 address the host points at now.
- `current_ipv6` (String) IPv6 address the host points at now, in dual-stack mode.
- `host` (String) The full host name, `label.zone`.
- `id` (String) KAS-assigned login, e.g. `dyn0123456`.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import allinkl_ddns_user.home dyn0123456
```
