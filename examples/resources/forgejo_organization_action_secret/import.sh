# Import an existing organization action secret using the organization name and the secret name.
# The secret value cannot be read back; the imported state holds no value.
terraform import forgejo_organization_action_secret.example my-org/MY_SECRET
