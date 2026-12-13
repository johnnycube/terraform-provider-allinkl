---
# Made by site/provider-reference.py from docs/resources/dns_record.md. Do not edit.
title: "allinkl_dns_record resource"
linkTitle: "allinkl_dns_record"
weight: 1000
description: "Arguments and import ID of allinkl_dns_record, the Terraform resource for one DNS record in a zone at all-inkl.com: zone, name, type, data and aux."
---

Manages a single DNS record in a zone hosted at all-inkl.com (KAS).

Guide: [Manage a whole DNS zone](/docs/dns-zone).

## Example Usage

```terraform
resource "allinkl_dns_record" "www" {
  zone = "example.org"
  name = "www"
  type = "A"
  data = "203.0.113.10"
}
```

## Schema

### Required

- `data` (String) Record payload, e.g. an IP address, hostname or TXT content.
- `type` (String) Record type in uppercase: A, AAAA, CNAME, MX, TXT, SRV, NS, CAA, ... The KAS API cannot change the type in place, so changing it forces a new record.
- `zone` (String) Registered domain the zone belongs to, e.g. `example.org` — KAS addresses a zone by the domain as registered, not by a subdomain. A record below a subdomain goes into `name` with dots, e.g. `zone = "example.org"` with `name = "_acme-challenge.www"`. Changing it forces a new record.

### Optional

- `aux` (Number) Auxiliary value: MX priority or SRV priority. 0 for other types. 0 to 65535. Default: `0`.
- `name` (String) Record name relative to the zone (e.g. `www`). Empty string for the zone apex. Default: the empty string.

### Read-Only

- `id` (String) Record id assigned by KAS.

## Import

Import is supported using the following syntax:

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import allinkl_dns_record.www example.org/12345
```
