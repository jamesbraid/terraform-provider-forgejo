terraform {
  required_providers {
    forgejo = {
      source = "svalabs/forgejo"
    }
  }
}

provider "forgejo" {
  host = "http://localhost:3000"
}

resource "forgejo_organization" "example" {
  name = "avatar_org"
}

# Avatar image, base64 encoded
resource "forgejo_organization_avatar" "example" {
  organization = forgejo_organization.example.name
  image        = filebase64("${path.module}/avatar.png")
}
