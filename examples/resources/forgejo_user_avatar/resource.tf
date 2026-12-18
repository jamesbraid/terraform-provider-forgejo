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

resource "forgejo_user" "example" {
  login    = "avatar_user"
  email    = "avatar_user@localhost.localdomain"
  password = "change-me-1234"
}

# Avatar image, base64 encoded
resource "forgejo_user_avatar" "example" {
  username = forgejo_user.example.login
  image    = filebase64("${path.module}/avatar.png")
}
