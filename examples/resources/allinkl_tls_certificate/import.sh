# KAS returns the certificate but never the key; without a key in the
# configuration the installed pair stays as it is.
terraform import allinkl_tls_certificate.www www.example.com
