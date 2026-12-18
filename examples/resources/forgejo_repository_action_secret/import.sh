# Import an existing repository action secret using the repository ID and the secret name.
# The secret value cannot be read back; the imported state holds no value.
terraform import forgejo_repository_action_secret.example 42/MY_SECRET
