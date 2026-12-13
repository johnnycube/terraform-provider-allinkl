---
# Made by site/provider-reference.py from docs/data-sources/cronjobs.md. Do not edit.
title: "allinkl_cronjobs data source"
linkTitle: "allinkl_cronjobs"
weight: 2006
description: "Attributes of allinkl_cronjobs, the Terraform data source that lists the cronjobs of an all-inkl.com account with URL, schedule and ID."
---

Reads all cronjobs of the KAS account.

Guide: [Databases, FTP, cronjobs and dynamic DNS](/docs/databases-ftp-cronjobs).

## Example Usage

```terraform
data "allinkl_cronjobs" "all" {}

output "inactive_cronjobs" {
  value = [for j in data.allinkl_cronjobs.all.cronjobs : j.comment if !j.active]
}
```

## Schema

### Read-Only

- `cronjobs` (Attributes List) Every cronjob of the account. (see [below for nested schema](#nested-schema-for-cronjobs))

### Nested Schema for `cronjobs`

Read-Only:

- `active` (Boolean) Whether the job runs.
- `comment` (String) Free text describing the job.
- `day_of_month` (String) Day-of-month field of the schedule.
- `day_of_week` (String) Day-of-week field of the schedule.
- `hour` (String) Hour field of the schedule.
- `http_user` (String) HTTP basic auth user.
- `id` (String) KAS-assigned id.
- `mail_address` (String) Address that receives the output of each run.
- `minute` (String) Minute field of the schedule.
- `month` (String) Month field of the schedule.
- `protocol` (String) `http` or `https`.
- `url` (String) Address the job requests, without the protocol.
