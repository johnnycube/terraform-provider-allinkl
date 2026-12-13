---
title: terraform-provider-allinkl documentation
linkTitle: Docs
description: How to manage DNS records, mailboxes, subdomains, certificates and databases at all-inkl.com with Terraform or OpenTofu, and import what exists.
weight: 1
sidebar:
  open: true
---

This is the documentation of terraform-provider-allinkl {{< version >}}, a provider for Terraform and OpenTofu that
manages an all-inkl.com account through the KAS API. Start with [getting started](/docs/getting-started), which reads
the account first and then writes one record.

| You want to | Read |
|---|---|
| give the provider a login, or keep passwords out of the state | [Credentials and state](/docs/credentials) |
| manage all records of a domain | [DNS zone](/docs/dns-zone) |
| bring in what exists already | [Import](/docs/import) |
| create mailboxes and forwards | [Mailboxes and forwards](/docs/mail) |
| create subdomains, set the PHP version | [Subdomains and domains](/docs/subdomains) |
| install a certificate | [TLS certificates](/docs/tls-certificates) |
| create a database, an FTP login, a cronjob or a dynamic DNS login | [Databases, FTP, cronjobs, dynamic DNS](/docs/databases-ftp-cronjobs) |
| look up an argument | [Resources](/docs/resources), [data sources](/docs/data-sources), [provider configuration](/docs/provider-configuration) |
| know why a plan takes minutes | [Flood protection](/docs/flood-protection) |
| know what is not possible | [Limits](/docs/limits) |
| move from 0.x to 1.0 | [Upgrade to 1.0](/docs/upgrade-to-1-0) |
| understand an error message | [Troubleshooting](/docs/troubleshooting) |

KAS stands for Kunden-Administrations-System, the customer panel of all-inkl.com. The provider is built on
[kasapi](https://allinkl.johanneskueber.com/kasapi/), a Go client for its API. Both are unofficial.

The commands on these pages are those of OpenTofu. With Terraform, write `terraform` instead of `tofu`; where the two
differ, the page says so.
