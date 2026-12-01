resource "allinkl_database" "shop" {
  comment             = "shop"
  password_wo         = var.database_password
  password_wo_version = 1 # bump after changing the variable
  allowed_hosts       = ["203.0.113.7"]
}

output "shop_database" {
  value = allinkl_database.shop.name
}
