---
# Made by site/provider-reference.py from docs/resources/cronjob.md. Do not edit.
title: "allinkl_cronjob resource"
linkTitle: "allinkl_cronjob"
weight: 1008
description: "Arguments and import ID of allinkl_cronjob, the Terraform resource for a cronjob at all-inkl.com, which requests a URL on a schedule."
---

Manages a cronjob of the all-inkl.com (KAS) account. A KAS cronjob requests a URL on a schedule; it does not run a command.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
resource "allinkl_cronjob" "nightly" {
  comment = "nightly import"
  url     = "example.org/cron.php"
  minute  = "30"
  hour    = "3"

  # Basic auth for the URL. The write-only password stays out of the plan and
  # state; bump the version to send a changed value.
  http_user                = "cron"
  http_password_wo         = var.cron_password
  http_password_wo_version = 1
  mail_address             = "ops@example.org"
  mail_subject             = "comment"
}
```

## Schema

### Required

- `comment` (String) Free text describing the job. KAS requires one.
- `url` (String) Address to request without the protocol, e.g. `example.org/cron.php`.

### Optional

> [!NOTE]
> [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `active` (Boolean) Whether the job runs. Default: `true`.
- `day_of_month` (String) Day of month: `1-31` or `*`. Default: `*`.
- `day_of_week` (String) Day of week: `0-7` or `*`; Sunday is `0` or `7`. Default: `*`.
- `hour` (String) Hour: `0-23`, `*` or a step. Default: `*`.
- `http_password` (String, Sensitive) HTTP basic auth password of `http_user`. Stored in the plan and state; works with any Terraform or OpenTofu version, prefer `http_password_wo` where available. Not read back from KAS, so drift is not detectable; changing the value sends it. Conflicts with `http_password_wo`.
- `http_password_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) HTTP basic auth password of `http_user`. Write-only: sent to KAS and never stored in the plan or state, so it can come from an ephemeral resource. Sent on create and whenever `http_password_wo_version` changes; a changed value alone is not detected. Requires Terraform 1.11 or OpenTofu 1.11.
- `http_password_wo_version` (Number) Any number; changing it sends `http_password_wo` to KAS again. Bump it to rotate the value.
- `http_user` (String) HTTP basic auth user. Set `http_password_wo` or `http_password` with it.
- `mail_address` (String) Address that receives the output of each run.
- `mail_condition` (String) No mail is sent when the output contains this word.
- `mail_subject` (String) `default`, or `comment` to use the comment as subject.
- `minute` (String) Minute: `0-59`, `*` or a step like `*/15`. Default: `*`.
- `month` (String) Month: `1-12` or `*`. Default: `*`.
- `protocol` (String) `https` (default) or `http`.

### Read-Only

- `id` (String) KAS-assigned id.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import allinkl_cronjob.nightly 325208
```
