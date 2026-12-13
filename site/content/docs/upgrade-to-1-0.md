---
title: Upgrade the allinkl provider from 0.x to 1.0
linkTitle: Upgrade to 1.0
weight: 140
description: "Move a configuration from terraform-provider-allinkl 0.4 or 0.5 to 1.0: filters become objects, address lists become sets."
---

Version 1.0 of the allinkl provider changes the mail filters and the type of some lists. The state converts itself on
the first run, and the configuration needs a few edits. Since 1.0 the schemas follow semantic versioning, so the next
change of this kind waits for 2.0.

The steps were tested from 0.5.1 and from 0.4.0 with OpenTofu. Back up the state and the configuration first. The older
provider cannot read the new state, so [the way back](#go-back) needs both:

```sh
tofu state pull > before-1.0.tfstate
```

## Raise the version

```terraform
terraform {
  required_providers {
    allinkl = {
      source  = "johnnycube/allinkl"
      version = "~> 1.0"
    }
  }
}
```

The lock file still names the old version. `tofu init -upgrade` replaces it.

## Rewrite the filters

A filter is an object now. `name:action` becomes `name` and `action`, and the part after `=` becomes `target`:

```terraform
# 0.x
filters = ["rspamd", "spamc_move:move=Junk"]

# 1.0
filters = [
  { name = "rspamd" },
  { name = "spamc_move", action = "move", target = "Junk" },
]
```

Until then the plan stops with `Incorrect attribute value type` and `object required, but have string`.

## Replace index expressions

These arguments are sets and have no order any more:

- `targets` of `allinkl_mail_forward`
- `copy_addresses`, `sender_aliases` and `allowed_clients` of `allinkl_mail_account`
- `allowed_hosts` of `allinkl_database`

Lists in square brackets work as before. An expression such as `allinkl_mail_forward.sales.targets[0]` fails with
`Invalid index`. Use `tolist(allinkl_mail_forward.sales.targets)[0]`, or `one(...)` where there is one element.

## Look at the plan

Coming from 0.5 the plan shows no change. Coming from 0.4 or older, every mailbox with a `password` shows one update in
place. The stored password was dropped from the state, and the update sends the value of the configuration again.

> [!WARNING]
> If the owner of the mailbox has changed the password since, this update sets it back to the one in the configuration.
> The plan does not show that. Delete the `password` line of such a mailbox before you apply; the mailbox then keeps the
> password it has.

## Other changes

| Resource | Before | 1.0 |
|---|---|---|
| {{< name allinkl_domain_settings >}} | without `redirect_status` and `active`, the domain was reset to no redirect and active | keeps what the domain has |
| {{< name allinkl_ddns_user >}} | a new `target_ip` replaced the login | changes the state only |
| {{< name allinkl_subdomain >}} | the import split the host at the first dot | at the longest domain of the account |

From versions before 0.4, two more apply: `type` of a DNS record has to be in uppercase, and `session_lifetime` has to
be between 1 and 30000.

## Take the passwords out of the state

1.0 gives databases, FTP logins, dynamic DNS logins, cronjobs and certificates the write-only arguments that mailboxes
got in 0.5. [Move from password to password_wo](/docs/credentials#move-from-password-to-password_wo) describes the
change. It sends the password once more, too.

## Go back

After the first apply with 1.0, the old version stops with `Resource instance managed by newer provider version`. To
return to it:

1. Put the old configuration back, with the old version in `required_providers`, for example `version = "~> 0.5.1"`.
2. Run `tofu init -upgrade`, which installs the old version.
3. Run `tofu state push -force before-1.0.tfstate`. Without `-force` the older state is refused.
4. Run `tofu plan` and check that it changes nothing.

Objects that you created after the backup are missing in that state. Import them before you apply. The way back was
tested from 1.0.1 to 0.4.0.
