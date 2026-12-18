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

# Webhook of the authenticated user
resource "forgejo_user_webhook" "example" {
  type   = "forgejo"
  active = true
  events = ["push"]
  config = {
    "content_type" = "json"
    "url"          = "http://example.com/invoke"
    # The "secret" key is write-only: never read back from the API.
    "secret" = "supersecret"
  }
}
