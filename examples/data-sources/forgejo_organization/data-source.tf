terraform {
  required_providers {
    forgejo = {
      source = "registry.terraform.io/jamesbraid/forgejo"
    }
  }
}

provider "forgejo" {
  host = "http://localhost:3000"
}

# Existing organization
data "forgejo_organization" "this" {
  name = "test_org"
}
