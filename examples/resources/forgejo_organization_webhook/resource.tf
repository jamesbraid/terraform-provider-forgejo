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
  name = "example_org"
}

# Organization webhook
resource "forgejo_organization_webhook" "example" {
  organization = forgejo_organization.example.name
  type         = "forgejo"
  active       = true
  events       = ["push", "pull_request"]
  config = {
    "content_type" = "json"
    "url"          = "http://example.com/invoke"
    # The "secret" key is write-only: never read back from the API.
    "secret" = "supersecret"
  }
}
