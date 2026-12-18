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

# OAuth2 application owned by the authenticated user
resource "forgejo_oauth2_application" "example" {
  name                = "example"
  redirect_uris       = ["https://example.com/callback"]
  confidential_client = true
}
