---
# Made by site/provider-reference.py from docs/data-sources/dns_records.md. Do not edit.
title: "allinkl_dns_records data source"
linkTitle: "allinkl_dns_records"
weight: 2000
description: "Attributes of allinkl_dns_records, the Terraform data source that lists every DNS record of a zone at all-inkl.com with its ID, type, data and priority."
---

Reads all DNS records of a KAS-hosted zone.

Guide: [Manage a whole DNS zone](/docs/dns-zone).

## Example Usage

```terraform
data "allinkl_dns_records" "all" {
  zone = "example.org"
}
```

## Schema

### Required

- `zone` (String) Zone host, e.g. `example.org`.

### Read-Only

- `records` (Attributes List) All records in the zone, including system records. (see [below for nested schema](#nested-schema-for-records))

### Nested Schema for `records`

Read-Only:

- `aux` (Number) Auxiliary value (MX/SRV priority).
- `changeable` (Boolean) Whether KAS allows modifying this record.
- `data` (String) Record payload (IP, hostname or text content).
- `id` (String) Record id assigned by KAS.
- `name` (String) Record name relative to the zone; empty for the zone apex.
- `type` (String) Record type, e.g. `A`, `MX`, `TXT`.
