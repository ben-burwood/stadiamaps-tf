# Copyright (c) HashiCorp, Inc.

resource "stadiamaps_api_key" "test_key" {
  property_id = "test_property_id"
}

output "test_property" {
  value = resource.stadiamaps_api_key.test_key
}
