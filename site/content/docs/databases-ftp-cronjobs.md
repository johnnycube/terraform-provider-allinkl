---
title: Databases, FTP, cronjobs and DynDNS at all-inkl
linkTitle: Databases, FTP, cronjobs, dynamic DNS
weight: 80
description: Create MySQL databases, FTP logins, cronjobs and dynamic DNS logins at all-inkl.com with Terraform or OpenTofu, and protect the data.
---

The allinkl provider manages four more kinds of objects at all-inkl.com. KAS gives each of them a login or a number,
which is the `id` of the resource, and demands a `comment` for each.

The examples take passwords from variables and send them as
[write-only arguments](/docs/credentials#what-the-state-contains), which needs Terraform or OpenTofu 1.11.

## Create a database

```terraform
variable "shop_database_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "allinkl_database" "shop" {
  comment             = "shop"
  password_wo         = var.shop_database_password
  password_wo_version = 1

  lifecycle {
    prevent_destroy = true
  }
}

output "shop_database" {
  value = allinkl_database.shop.name
}
```

The name of the database and its user are the same, for example `d0123456`. You cannot choose it.

Destroying the resource deletes the database with everything in it. `prevent_destroy` stops a `tofu destroy`, but not
the removal of the whole block.

From outside, nobody can connect. `allowed_hosts` opens it for addresses or networks. Here without the password:

```terraform
resource "allinkl_database" "shop" {
  comment       = "shop"
  allowed_hosts = ["192.0.2.7"]
}
```

KAS lists `localhost` on its own. Do not write it into the argument.

## Create an FTP login

```terraform
variable "ftp_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "allinkl_ftp_user" "logs" {
  path                = "/logs/"
  comment             = "log reader"
  password_wo         = var.ftp_password
  password_wo_version = 1
  write               = false
}
```

The login sees `path` and what is below it. `read`, `write` and `list` are permissions, and `virus_scan` has uploads
scanned. All four are on if you do not say otherwise.

## Create a cronjob

```terraform
resource "allinkl_cronjob" "nightly" {
  comment = "nightly import"
  url     = "example.org/cron.php"
  minute  = "30"
  hour    = "3"
}
```

A cronjob at all-inkl.com requests a URL; it runs no command. Write `url` without the protocol, which `protocol` sets:
`https`, or `http`. Fields that you leave out are `*`, so without `minute` the job would run sixty times in the hour.

For a URL behind basic authentication, add `http_user` and `http_password_wo` with `http_password_wo_version`.
`mail_address` receives the output of each run.

Version 1.0 cannot take `http_user` and `mail_address` away again. If you delete one of them, the apply reports success,
KAS keeps the value, and the next plan shows the same change. Set another address, or replace the job with `tofu apply
-replace=allinkl_cronjob.nightly`.

## Create a dynamic DNS login

```terraform
variable "ddns_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "allinkl_ddns_user" "home" {
  zone                = "example.org"
  label               = "home"
  comment             = "at home"
  password_wo         = var.ddns_password
  password_wo_version = 1
  target_ip           = "192.0.2.4"
}

output "ddns" {
  value = "${allinkl_ddns_user.home.id} updates ${allinkl_ddns_user.home.host}"
}
```

Put the login and the password into your router. From then on `home.example.org` follows its address.

`target_ip` is the address to start with, and creating the login needs it. The router changes the address afterwards,
and the plan does not show that as a difference. `current_ip` has the address of the moment. A changed `target_ip`
updates the state and does not move the host.

With `dual_stack = true` the host can have an IPv6 address beside the IPv4 address.
