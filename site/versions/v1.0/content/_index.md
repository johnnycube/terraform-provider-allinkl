---
title: terraform-provider-allinkl
statement: A Terraform and OpenTofu provider for all-inkl.com
lead: >-
  Keep the DNS records, mailboxes, subdomains, certificates and databases of an all-inkl account in files, see each
  change as a plan, and import what exists already. The provider is `johnnycube/allinkl` in both registries.
actions:
  - { text: Get started, link: /docs/getting-started }
  - { text: Resources, link: /docs/resources }
record: web
---

## First plan

Save this as `main.tf`:

```terraform
terraform {
  required_providers {
    allinkl = {
      source  = "johnnycube/allinkl"
      version = "~> 1.0"
    }
  }
}

provider "allinkl" {}

data "allinkl_domains" "all" {}

output "domains" {
  value = data.allinkl_domains.all.domains[*].name
}
```

Give the login and the password of the KAS, the customer panel of all-inkl.com, in the environment. With OpenTofu:

```sh
export KAS_LOGIN=w0123456
export KAS_PASSWORD='…'
tofu init
tofu plan
```

With Terraform it is `terraform init` and `terraform plan`. The plan only reads, and prints the domains of the account:

```text
Changes to Outputs:
  + domains = [
      + "example.net",
      + "example.org",
    ]
```

[Getting started](/docs/getting-started) goes on from here to the first record. If the zone has records already,
[import them](/docs/dns-zone#bring-in-a-zone-that-exists) before you write new ones.

## What it does not do

- It cannot request a Let's Encrypt certificate, because the KAS API has no call for it. You switch that on [in the KAS
  panel](/docs/subdomains#lets-encrypt), or [bring a certificate](/docs/tls-certificates).
- It does not register, transfer or delete a domain. It changes the [settings of a domain](/docs/subdomains#domains)
  that exists.
- It is not fast. The API demands a pause after every call, and a plan makes a call for [every object you
  manage](/docs/flood-protection).
- It cannot set a TTL. The [list of limits](/docs/limits) has the rest.

For one change by hand, [kascli](https://allinkl.johanneskueber.com/kasapi/) is quicker. For records that follow the
services of a Kubernetes cluster, use [external-dns](https://allinkl.johanneskueber.com/external-dns/).
