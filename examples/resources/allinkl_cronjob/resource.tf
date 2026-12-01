resource "allinkl_cronjob" "nightly" {
  comment = "nightly import"
  url     = "example.com/cron.php"
  minute  = "30"
  hour    = "3"

  # Basic auth for the URL. The write-only password stays out of the plan and
  # state; bump the version to send a changed value.
  http_user                = "cron"
  http_password_wo         = var.cron_password
  http_password_wo_version = 1
  mail_address             = "ops@example.com"
  mail_subject             = "comment"
}
