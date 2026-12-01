# home.example.com follows the address a router reports with this login.
resource "allinkl_ddns_user" "home" {
  zone                = "example.com"
  label               = "home"
  comment             = "at home"
  password_wo         = var.ddns_password
  password_wo_version = 1
  target_ip           = "203.0.113.4" # initial address, used on create
  dual_stack          = true
}
