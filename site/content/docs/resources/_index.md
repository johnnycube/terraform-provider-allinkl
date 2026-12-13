---
# Made by site/provider-reference.py from docs/resources and examples/. Do not edit.
title: "Resources and their import IDs"
linkTitle: "Resources"
weight: 100
description: "The ten resources of the allinkl provider for Terraform and OpenTofu, what each one manages at all-inkl.com, and the ID that terraform import takes."
---

The allinkl provider has ten resources for what an account at all-inkl.com holds. Each page lists every argument
and attribute, generated from the schema of the provider. How to bring in what exists already is described in
[Import existing objects](/docs/import).

| Resource | What it does | Import ID, for example |
|---|---|---|
| [{{< name allinkl_dns_record >}}](/docs/resources/dns_record) | Manages a single DNS record in a zone hosted at all-inkl.com (KAS). | `example.org/12345` |
| [{{< name allinkl_mail_account >}}](/docs/resources/mail_account) | Manages a mailbox hosted at all-inkl.com (KAS). | `m1234567` |
| [{{< name allinkl_mail_forward >}}](/docs/resources/mail_forward) | Manages a mail forward (redirect) at all-inkl.com (KAS). | `sales@example.org` |
| [{{< name allinkl_subdomain >}}](/docs/resources/subdomain) | Manages a subdomain at all-inkl.com (KAS): its document root or redirect, PHP version and activation. | `blog.example.org` |
| [{{< name allinkl_domain_settings >}}](/docs/resources/domain_settings) | Manages the host settings of a domain that exists in the KAS account: document root or redirect, PHP version and activation. | `example.org` |
| [{{< name allinkl_tls_certificate >}}](/docs/resources/tls_certificate) | Installs a TLS certificate on a domain or subdomain hosted at all-inkl.com (KAS) and sets the HTTPS redirect and HSTS. | `www.example.org` |
| [{{< name allinkl_ftp_user >}}](/docs/resources/ftp_user) | Manages an additional FTP login of the all-inkl.com (KAS) account. | `f0123456` |
| [{{< name allinkl_database >}}](/docs/resources/database) | Manages a MySQL database of the all-inkl.com (KAS) account. | `d0123456` |
| [{{< name allinkl_cronjob >}}](/docs/resources/cronjob) | Manages a cronjob of the all-inkl.com (KAS) account. | `325208` |
| [{{< name allinkl_ddns_user >}}](/docs/resources/ddns_user) | Manages a dynamic DNS login of the all-inkl.com (KAS) account: one host name that a router or script keeps pointed at its current address with the login and password. | `dyn0123456` |
