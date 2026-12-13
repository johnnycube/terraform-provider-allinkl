# A generated password that never reaches the plan or state: the ephemeral
# resource feeds password_wo, and the same value can go to a secret store
# through another write-only attribute in the same apply.
ephemeral "random_password" "info" {
  length = 32
}

resource "allinkl_mail_account" "info" {
  local_part          = "info"
  domain              = "example.com"
  password_wo         = ephemeral.random_password.info.result
  password_wo_version = 1 # bump to rotate
  copy_addresses      = ["archive@example.org"]

  # Addresses this mailbox may send from. Receiving under an alias
  # is a separate allinkl_mail_forward.
  sender_aliases = ["contact@example.com"]

  # Standard filters: names from data.allinkl_mail_filters; content
  # filters take an action, move and forward a target.
  filters = [
    { name = "rspamd" },
    { name = "spamc_move", action = "move", target = "Junk" },
  ]
}

# An existing mailbox adopted without its password: KAS keeps the password it
# has. Only the office network and webmail may access it, with an
# out-of-office reply for a fixed window.
import {
  to = allinkl_mail_account.office
  id = "m1234567"
}

resource "allinkl_mail_account" "office" {
  local_part      = "office"
  domain          = "example.com"
  allowed_clients = ["203.0.113.0/24", "webmail"]

  responder = {
    text  = "The office is closed until 4 January."
    start = "2026-12-24T00:00:00+01:00"
    end   = "2027-01-04T00:00:00+01:00"
  }
}

# A password you choose, e.g. from terraform.tfvars, still write-only.
variable "sales_password" {
  type      = string
  sensitive = true
  ephemeral = true # or the value is in a saved plan
}

resource "allinkl_mail_account" "sales" {
  local_part          = "sales"
  domain              = "example.com"
  password_wo         = var.sales_password
  password_wo_version = 1 # bump after changing the variable
}

# The same with password, for Terraform/OpenTofu before 1.11. The value is
# stored in the plan and state.
variable "support_password" {
  type      = string
  sensitive = true
}

resource "allinkl_mail_account" "support" {
  local_part = "support"
  domain     = "example.com"
  password   = var.support_password
}
