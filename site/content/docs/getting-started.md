---
title: Manage all-inkl.com with Terraform or OpenTofu
linkTitle: Getting started
weight: 10
description: Set up the allinkl provider for Terraform or OpenTofu, read the domains of an all-inkl.com account, then create, change and delete a DNS record.
---

The allinkl provider connects Terraform or OpenTofu to an account at all-inkl.com. This page starts in an empty
directory. The first run only reads, the second one creates a DNS record that nobody uses, and the last one removes it.

You need [OpenTofu](https://opentofu.org/docs/intro/install/) or
[Terraform](https://developer.hashicorp.com/terraform/install), and the login and password of the KAS. The login is a
`w` and digits, such as `w0123456`.

The provider speaks version 6 of the plugin protocol, which came with Terraform 1.0. Its tests run with the current
Terraform, the current OpenTofu and OpenTofu 1.8. From 1.11 on, both can
[keep passwords out of the state](/docs/credentials#what-the-state-contains).

## Give the provider a login

The provider reads `KAS_LOGIN` and `KAS_PASSWORD`. In bash, `read` takes the password without showing it and without a
trace in the history:

```bash
export KAS_LOGIN=w0123456
read -rsp 'KAS password: ' KAS_PASSWORD && export KAS_PASSWORD
```

In zsh the second line is `read -rs 'KAS_PASSWORD?KAS password: ' && export KAS_PASSWORD`.

## Read the account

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

`tofu init` downloads the provider from the registry and checks its signature:

```console
$ tofu init
Initializing provider plugins...
- Finding johnnycube/allinkl versions matching "~> 1.0"...
- Installing johnnycube/allinkl v1.0.1...
- Installed johnnycube/allinkl v1.0.1 (signed, key ID D2836A78BEEAD4E8)
```

Terraform has the same provider in its own registry and prints `self-signed` with the same key ID. Commit the file
`.terraform.lock.hcl` that `init` wrote. It pins the version and its checksums.

Now read:

```console
$ tofu plan
data.allinkl_domains.all: Reading...
data.allinkl_domains.all: Read complete after 2s

Changes to Outputs:
  + domains = [
      + "example.net",
      + "example.org",
    ]
```

If you see an error instead, look it up in [troubleshooting](/docs/troubleshooting).

## Create a record

Add a resource. Put one of your own domains in `zone`:

```terraform
resource "allinkl_dns_record" "test" {
  zone = "example.org"
  name = "terraform-test"
  type = "TXT"
  data = "hello"
}
```

`tofu apply` shows the plan and waits for `yes`:

```console
$ tofu apply
  # allinkl_dns_record.test will be created
  + resource "allinkl_dns_record" "test" {
      + aux  = 0
      + data = "hello"
      + id   = (known after apply)
      + name = "terraform-test"
      + type = "TXT"
      + zone = "example.org"
    }

Plan: 1 to add, 0 to change, 0 to destroy.

allinkl_dns_record.test: Creating...
allinkl_dns_record.test: Creation complete after 4s [id=1005]
```

The number is the ID that KAS gave the record. The resource knows the record by this ID from now on, in the file
`terraform.tfstate`.

## Change it and remove it

Change `hello` to something else and run `tofu apply` again. The plan says `will be updated in-place`, and the ID stays.
A new `type` or `zone` would replace the record by another one.

Then delete the block from `main.tf` and apply once more. The plan has `1 to destroy`, and the record is gone.

## Before the second person joins

The state is a file in your directory so far, and it belongs into no repository. Put this into `.gitignore`:

```text
.terraform/
*.tfstate
*.tfstate.*
*.tfvars
```

For work in a team or in CI, move the state to a remote backend that encrypts it and locks it.
[Credentials and state](/docs/credentials) says what the state contains.

If the domain is in use, go on with [a zone that exists](/docs/dns-zone#bring-in-a-zone-that-exists). The provider does
not look whether KAS has a record already; a second `A` record for `www` would stand beside the first.
