# A certificate obtained elsewhere, for example by an ACME client that solved
# the DNS-01 challenge through allinkl_dns_record. The key is write-only; a
# new certificate takes the configured key along, and a changed key alone
# needs a version bump.
resource "allinkl_tls_certificate" "www" {
  host                   = "www.example.com"
  certificate            = file("${path.module}/certs/www.example.com.crt")
  private_key_wo         = file("${path.module}/certs/www.example.com.key")
  private_key_wo_version = 1
  bundle                 = file("${path.module}/certs/chain.pem")
  force_https            = true
  hsts_max_age           = 31536000
}
