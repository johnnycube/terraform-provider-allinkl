# A login that may read and list the access logs, nothing else.
resource "allinkl_ftp_user" "logs" {
  path                = "/logs/"
  comment             = "log reader"
  password_wo         = var.ftp_password
  password_wo_version = 1 # bump after changing the variable
  write               = false
}
