---
title: Credentials and secrets in the Terraform state
linkTitle: Credentials and state
weight: 20
description: Give the allinkl provider a KAS login, handle kas_auth_type_disabled and two-factor logins, and keep passwords out of the Terraform state.
---

The allinkl provider logs in to the KAS API with the login and the password of the KAS. They come from the environment
or from the provider block, and neither ends up in the state. Passwords that you set on mailboxes, databases and other
objects can end up there, and this page says which and how to avoid it.

Two more variables, `KAS_API_ENDPOINT` and `KAS_AUTH_ENDPOINT`, send the provider [to another
API](/docs/provider-configuration#endpoints), which then receives the credentials.

## Where the login comes from

| Argument | Environment variable | Default |
|---|---|---|
| `login` | `KAS_LOGIN` | none, required |
| `password` | `KAS_PASSWORD` | none, required |
| `auth_type` | `KAS_AUTH_TYPE` | `sha1` |
| `otp` | `KAS_OTP` | none |
| `session_lifetime` | `KAS_SESSION_LIFETIME` | 1800 seconds |

An argument in the provider block wins over the variable. With both credentials in the environment, the block is empty,
and no file of the project knows the account:

```terraform
provider "allinkl" {}
```

If you prefer a variable, mark it as sensitive. Since Terraform 1.10 and OpenTofu 1.11 it can be `ephemeral` as well,
and then a saved plan file does not contain it either. Applying that file needs the variable again:

```terraform
variable "kas_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

provider "allinkl" {
  login    = "w0123456"
  password = var.kas_password
}
```

A subaccount is a login of its own and sees only what belongs to it. One with the domain you automate, and nothing else,
limits what a lost password can do.

## Two accounts in one configuration

```terraform
provider "allinkl" {}

provider "allinkl" {
  alias    = "shop"
  login    = "w0999999"
  password = var.shop_password
}

resource "allinkl_dns_record" "shop" {
  provider = allinkl.shop

  zone = "example.org"
  name = "www"
  type = "CNAME"
  data = "example.org."
}
```

Do not use an alias for a second block with the same login. Each block keeps the pauses of the API by itself, and the
two would [run into flood protection](/docs/flood-protection#two-runs-one-account).

## SHA1 login and kas_auth_type_disabled

By default the provider sends the SHA1 digest of the password, `auth_type = "sha1"`. An account can refuse that with the
error `kas_auth_type_disabled`. Switch to the other type then:

```terraform
provider "allinkl" {
  auth_type = "plain"
}
```

or `export KAS_AUTH_TYPE=plain`. The password then goes over the connection as it is. Both types rely on TLS for their
protection, since whoever reads the digest can log in with it. The provider demands TLS 1.2 or newer and follows no
redirects.

## Two-factor authentication

Set `KAS_OTP` to the current PIN of the authenticator app. A PIN serves one login, and `tofu apply` logs in twice, once
for the plan and once for the changes. Give each step a run and a PIN of its own:

```sh
KAS_OTP=123456 tofu plan -out=change.tfplan
KAS_OTP=654321 tofu apply change.tfplan
```

An unattended pipeline needs a login without two-factor authentication. The PIN goes to the API as its documentation
describes; no account with two-factor authentication was available to confirm it.

## What the state contains

Terraform and OpenTofu write every argument of a resource into the state, in plain text. `sensitive` only hides a value
in the output. These arguments are secrets, and each has a write-only twin that never reaches the state:

| Resource | In the plan and the state | Not in the state |
|---|---|---|
| {{< name allinkl_mail_account >}} | `password` | `password_wo` |
| {{< name allinkl_database >}} | `password` | `password_wo` |
| {{< name allinkl_ftp_user >}} | `password` | `password_wo` |
| {{< name allinkl_ddns_user >}} | `password` | `password_wo` |
| {{< name allinkl_cronjob >}} | `http_password` | `http_password_wo` |
| {{< name allinkl_tls_certificate >}} | `private_key` | `private_key_wo` |

A saved plan is a different matter. `tofu plan -out` stores the values of all variables in the file, in plain text, also
of those that are only `sensitive`. The secret stays out of it if the variable is `ephemeral = true` as well, or if the
value comes from an ephemeral resource or from `file(...)`.

The write-only form needs Terraform 1.11 or OpenTofu 1.11:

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
}
```

Since the value is not in the state, a new one is not noticed. To change the password, change the value and the number
in `password_wo_version`. The number itself means nothing.

The KAS API reports no password to the provider, so a password changed in the panel shows in no plan, with either form.

What stays in the state in any case: addresses of mailboxes and forwards, logins, paths, allowed hosts, the text of an
autoresponder. Treat it as confidential even without passwords.

## Move from password to password_wo

Replace `password` by `password_wo` and `password_wo_version = 1`, with the same value from an ephemeral variable, and
apply. The plan shows an update in place, and the state no longer has the password.

The update sends the password to KAS. If the owner of a mailbox has changed it since, theirs is overwritten. For such a
mailbox delete `password` and add nothing: that also clears the state, and the mailbox keeps the password it has.

Older copies still do: `terraform.tfstate.backup`, the versions a remote backend keeps, and saved plans. If others could
read them, set a new password as well.

## Encrypt the state

A remote backend usually encrypts at rest. OpenTofu can also encrypt the state itself, before it leaves the machine. For
a new project:

```terraform
variable "state_passphrase" {
  type      = string
  sensitive = true
}

terraform {
  encryption {
    key_provider "pbkdf2" "passphrase" {
      passphrase = var.state_passphrase
    }
    method "aes_gcm" "default" {
      keys = key_provider.pbkdf2.passphrase
    }
    state {
      method   = method.aes_gcm.default
      enforced = true
    }
    plan {
      method   = method.aes_gcm.default
      enforced = true
    }
  }
}
```

`TF_VAR_state_passphrase` supplies the passphrase, 16 characters or more. Without it the state cannot be read, so keep
it where you keep the KAS password. For a state that exists unencrypted, read
[the OpenTofu documentation](https://opentofu.org/docs/language/state/encryption/) first. Terraform has no counterpart.
