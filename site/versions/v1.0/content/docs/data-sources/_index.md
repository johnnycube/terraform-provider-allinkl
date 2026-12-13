---
# Made by site/provider-reference.py from docs/data-sources. Do not edit.
title: "Data sources"
weight: 110
description: "The eight data sources of the allinkl provider for Terraform and OpenTofu. Each one lists all objects of one kind in an all-inkl.com account."
---

The allinkl provider has eight data sources. Each one reads a whole list with a single call to the KAS API: all
records of a zone, all domains, all databases. None of them returns a password.

| Data source | What it reads |
|---|---|
| [{{< name allinkl_dns_records >}}](/docs/data-sources/dns_records) | Reads all DNS records of a KAS-hosted zone. |
| [{{< name allinkl_domains >}}](/docs/data-sources/domains) | Reads all domains hosted in the KAS account with their host settings. |
| [{{< name allinkl_subdomains >}}](/docs/data-sources/subdomains) | Reads all subdomains of the KAS account with their host settings. |
| [{{< name allinkl_mail_filters >}}](/docs/data-sources/mail_filters) | Reads the standard mail filters the KAS account may use. |
| [{{< name allinkl_ftp_users >}}](/docs/data-sources/ftp_users) | Reads all FTP logins of the KAS account, the account's own login included. |
| [{{< name allinkl_databases >}}](/docs/data-sources/databases) | Reads all MySQL databases of the KAS account. |
| [{{< name allinkl_cronjobs >}}](/docs/data-sources/cronjobs) | Reads all cronjobs of the KAS account. |
| [{{< name allinkl_ddns_users >}}](/docs/data-sources/ddns_users) | Reads all dynamic DNS logins of the KAS account. |
