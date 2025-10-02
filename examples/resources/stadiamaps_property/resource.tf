# Copyright (c) HashiCorp, Inc.

resource "stadiamaps_property" "testing" {
  name = "example-property"
}

output "test_property" {
  value = resource.stadiamaps_property.testing
}
