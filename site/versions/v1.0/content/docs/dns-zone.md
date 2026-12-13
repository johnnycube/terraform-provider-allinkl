---
title: Manage an all-inkl.com DNS zone in Terraform
linkTitle: DNS zone
weight: 30
description: Import every DNS record of an all-inkl.com zone into Terraform or OpenTofu, keep a zone as a map, and write MX, SPF, DMARC, CAA and SRV records.
---

The allinkl provider has one resource for a DNS record and none for a whole zone. You manage a zone by having all of its
records in the configuration, and a new project starts with an import of those that exist.

A zone is a domain as it is registered, `example.org`. A record below a subdomain has a name with dots:
`_acme-challenge.www` in the zone `example.org`. The name of the zone's own records is the empty string.

## Bring in a zone that exists

The data source `allinkl_dns_records` reads the zone with one call. This configuration turns the answer into `import`
blocks, which need Terraform 1.5 or OpenTofu. Save it as `export.tf`, beside the file with the provider, and replace
`example.org` in both places:

```terraform
data "allinkl_dns_records" "zone" {
  zone = "example.org"
}

output "imports" {
  value = join("\n", [
    for r in data.allinkl_dns_records.zone.records : <<-EOT
    import {
      to = allinkl_dns_record.${join("_", compact([lower(r.type), trim(replace(r.name, "/[^0-9A-Za-z]+/", "_"), "_"), r.id]))}
      id = "example.org/${r.id}"
    }
    EOT
    if r.changeable && !startswith(r.name, "_acme-challenge")
  ])
}
```

The condition at the end leaves out the records that KAS keeps for itself, such as the NS records, and the
`_acme-challenge` records, which belong to cert-manager or certbot. Write the blocks to a
file and let `plan` generate the resources:

```sh
tofu apply
tofu output -raw imports > imports.tf
rm export.tf
tofu plan -generate-config-out=dns.tf
```

`dns.tf` now has one resource for every record, named after type, name and ID:

```terraform
resource "allinkl_dns_record" "mx_101" {
  aux  = 10
  data = "mail.example.org."
  name = ""
  type = "MX"
  zone = "example.org"
}
```

Check that the plan changes nothing, then apply it. The `import` blocks have done their work afterwards:

```console
$ tofu apply
Plan: 8 to import, 0 to add, 0 to change, 0 to destroy.
...
Apply complete! Resources: 8 imported, 0 added, 0 changed, 0 destroyed.
$ rm imports.tf
$ tofu plan
No changes. Your infrastructure matches the configuration.
```

From now on these records belong to Terraform, and [deleting a block deletes the
record](#delete-a-record-or-let-go-of-it).

Each record costs one call in every plan, so a large zone [takes its time](/docs/flood-protection). The recipe was
tested with OpenTofu 1.13 and Terraform 1.17 against a simulated KAS API.

To rename a resource later, for example `mx_101` to `mail`, add a `moved` block. Without it, the plan deletes the record
and creates it again:

```terraform
moved {
  from = allinkl_dns_record.mx_101
  to   = allinkl_dns_record.mail
}
```

## Delete a record or let go of it

Without a resource block, the next apply deletes the record from the live zone. `tofu destroy` deletes all of them.
`prevent_destroy` stops both the destroy and a replacement:

```terraform
resource "allinkl_dns_record" "mx_101" {
  zone = "example.org"
  name = ""
  type = "MX"
  data = "mail.example.org."
  aux  = 10

  lifecycle {
    prevent_destroy = true
  }
}
```

It does not help when you delete the whole block, because the setting goes with it. To take a record out of Terraform
and leave it in the zone, replace its block by a [`removed`
block](/docs/import#stop-managing-an-object-without-deleting-it).

If the state is lost, do not apply. The plan wants to create every record again, and KAS would add them beside those
that exist. Restore the state from a backup, or import the zone once more.

## Keep a zone as a map

> [!WARNING]
> Use the map as it is for an empty zone only. Applied to a zone that has these records already, it creates all of them
> a second time. A second SPF record makes SPF fail, and a second MX record stays when you change the first.

For a zone that you write yourself, one resource with `for_each` is shorter than many blocks:

```terraform
locals {
  records = {
    apex  = { name = "", type = "A", data = "192.0.2.10" }
    apex6 = { name = "", type = "AAAA", data = "2001:db8::10" }
    www   = { name = "www", type = "CNAME", data = "example.org." }
    mx    = { name = "", type = "MX", data = "mail.example.org.", aux = 10 }
    spf   = { name = "", type = "TXT", data = "v=spf1 mx ~all" }
    dmarc = { name = "_dmarc", type = "TXT", data = "v=DMARC1; p=none" }
    caa   = { name = "", type = "CAA", data = "0 issue \"letsencrypt.org\"" }
    sip   = { name = "_sip._tcp", type = "SRV", data = "5 5060 sip.example.org.", aux = 10 }
  }
}

resource "allinkl_dns_record" "this" {
  for_each = local.records

  zone = "example.org"
  name = each.value.name
  type = each.value.type
  data = each.value.data
  aux  = try(each.value.aux, 0)
}
```

The key on the left belongs to you. It is the address of the record in the state, `allinkl_dns_record.this["spf"]`, and
changing it replaces the record. `prevent_destroy` in this resource also stops the deletion of a single key.

### From imported records to the map

Import the zone [as above](#bring-in-a-zone-that-exists) and apply. Then write the map with the same values, delete
`dns.tf`, and add one `moved` block for each record:

```terraform
moved {
  from = allinkl_dns_record.mx_101
  to   = allinkl_dns_record.this["mx"]
}

moved {
  from = allinkl_dns_record.txt_100
  to   = allinkl_dns_record.this["spf"]
}
```

The plan has to end with `0 to add, 0 to change, 0 to destroy`. A record that it wants to create and another that it
wants to destroy are a pair whose `moved` block is missing. After the apply you can delete the `moved` blocks.

## Write the values

- `type` is in uppercase. `a` is an error.
- End a host name in `data` with a dot. Without it a name server reads the name as relative to the zone.
- `aux` is the priority of an MX or SRV record, and `0` for the others.
- TXT data needs no quotes around it.
- If KAS reports a value in another spelling, with a dot at the end or with quotes, the provider keeps yours and shows
  no difference.

There is no argument for a TTL, because the KAS API has none.

`type` and `zone` cannot change in place. The plan then says `must be replaced`, and for the moment between the deletion
and the creation the name has no record.

## What the provider does not notice

Records that you did not import stay as they are, and a plan does not mention them. If you create a record that the zone
has already, KAS adds a second one beside it, and the name answers with both.

Leave the `_acme-challenge` records of other programs out of the configuration. cert-manager and certbot add and remove
them.

To see what a zone has and Terraform does not manage, compare it with the data source. This output goes with the
[map](#keep-a-zone-as-a-map), whose resource is `allinkl_dns_record.this`:

```terraform
data "allinkl_dns_records" "zone" {
  zone = "example.org"
}

output "unmanaged" {
  value = [
    for r in data.allinkl_dns_records.zone.records : "${r.type} ${r.name} ${r.data}"
    if r.changeable && !contains([for m in allinkl_dns_record.this : m.id], r.id)
  ]
}
```

For resources with names of their own, list them in place of `allinkl_dns_record.this`: `[allinkl_dns_record.mx_101,
allinkl_dns_record.txt_100]`.

If records follow the services of a Kubernetes cluster, leave them to
[external-dns](https://allinkl.johanneskueber.com/external-dns/) and do not import them here. Two owners of one record
undo each other's changes.
