# Copyright (c) HashiCorp, Inc.

# Example usage of the stadiamaps_domain resource

resource "stadiamaps_domain" "example" {
  property_id = 12345
  base_domain = "example.com"
  wildcard    = true
  subdomain   = "www"
}

output "domain_id" {
  value = stadiamaps_domain.example.id
}
