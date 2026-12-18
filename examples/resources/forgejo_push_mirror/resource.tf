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

variable "mirror_token" {
  type      = string
  sensitive = true
}

# Push mirror of a repository to another Git host
resource "forgejo_push_mirror" "example" {
  owner           = "tfadmin"
  repository      = "personal_test_repo"
  remote_address  = "https://git.example.com/tfadmin/personal_test_repo.git"
  remote_username = "mirror-user"
  remote_password = var.mirror_token
  branch_filter   = "main"
  interval        = "8h0m0s"
  sync_on_commit  = true
}
