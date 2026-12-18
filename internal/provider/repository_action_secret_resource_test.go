package provider_test

import (
	"regexp"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4"
	"fmt"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/stretchr/testify/require"
	"os"
	"time"
)

func TestAccRepositoryActionSecretResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing (non-existent repository)
			{
				Config: providerConfig + `
resource "forgejo_repository_action_secret" "test" {
	repository_id = -1
	name          = "my_secret"
	data          = "my_secret_value"
}`,
				ExpectError: regexp.MustCompile("Repository with ID -1 not found"),
			},
			// Create and Read testing
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name        = "test_repo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id = forgejo_repository.test.id
	name          = "my_secret"
	data          = "my_secret_value"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_secret")),
					statecheck.ExpectSensitiveValue("forgejo_repository_action_secret.test", tfjsonpath.New("data")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Recreate and Read testing
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name        = "test_repo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id = forgejo_repository.test.id
	name          = "my_new_secret"
	data          = "my_secret_value"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_new_secret")),
					statecheck.ExpectSensitiveValue("forgejo_repository_action_secret.test", tfjsonpath.New("data")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name        = "test_repo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id = forgejo_repository.test.id
	name          = "my_new_secret"
	data          = "my_new_secret_value"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_new_secret")),
					statecheck.ExpectSensitiveValue("forgejo_repository_action_secret.test", tfjsonpath.New("data")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Recreate and Read testing (long name)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name        = "test_repo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id = forgejo_repository.test.id
	name          = "my_new_secret_with_a_very_long_name_that_is_over_30_characters_long"
	data          = "my_new_secret_value"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_new_secret_with_a_very_long_name_that_is_over_30_characters_long")),
					statecheck.ExpectSensitiveValue("forgejo_repository_action_secret.test", tfjsonpath.New("data")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccRepositoryActionSecretValidationDataConfig(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Check data and data_wo are mutually exclusive
			{
				Config: providerConfig + `
resource "forgejo_repository_action_secret" "test" {
	repository_id = 1
	name          = "my_wo_secret"
	data          = "my_secret_value"
	data_wo       = "my_wo_secret_value"
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`2 attributes specified when one \(and only one\) of`),
			},
			// Check one of data or data_wo is required
			{
				Config: providerConfig + `
resource "forgejo_repository_action_secret" "test" {
	repository_id = 1
	name          = "my_wo_secret"
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`No attribute specified when one \(and only one\) of`),
			},
			// Check data_wo_version requires data_wo
			{
				Config: providerConfig + `
resource "forgejo_repository_action_secret" "test" {
	repository_id   = 1
	name            = "my_wo_secret"
	data            = "my_secret_value"
	data_wo_version = 1
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Attribute "data_wo" must be specified when`),
			},
		},
	})
}

func TestAccRepositoryActionSecretResourceWriteOnly(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing (write-only data without version)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name = "test_repo_wo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id = forgejo_repository.test.id
	name          = "my_wo_secret"
	data_wo       = "my_wo_value"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_wo_secret")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing (adding data_wo_version)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name = "test_repo_wo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id   = forgejo_repository.test.id
	name            = "my_wo_secret"
	data_wo         = "my_wo_value"
	data_wo_version = 1
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_wo_secret")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Changing the write-only value alone is not detected (by design)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name = "test_repo_wo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id   = forgejo_repository.test.id
	name            = "my_wo_secret"
	data_wo         = "my_changed_wo_value"
	data_wo_version = 1
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_wo_secret")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing (bumping data_wo_version)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name = "test_repo_wo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id   = forgejo_repository.test.id
	name            = "my_wo_secret"
	data_wo         = "my_changed_wo_value"
	data_wo_version = 2
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_wo_secret")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing (switching to data)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name = "test_repo_wo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id = forgejo_repository.test.id
	name          = "my_wo_secret"
	data          = "my_secret_value"
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_wo_secret")),
					statecheck.ExpectSensitiveValue("forgejo_repository_action_secret.test", tfjsonpath.New("data")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing (switching back to write-only data)
			{
				Config: providerConfig + `
resource "forgejo_repository" "test" {
	name = "test_repo_wo"
}
resource "forgejo_repository_action_secret" "test" {
	repository_id   = forgejo_repository.test.id
	name            = "my_wo_secret"
	data_wo         = "my_wo_value"
	data_wo_version = 3
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("forgejo_repository_action_secret.test", tfjsonpath.New("repository_id"), "forgejo_repository.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("name"), knownvalue.StringExact("my_wo_secret")),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("data_wo_version"), knownvalue.Int64Exact(3)),
					statecheck.ExpectKnownValue("forgejo_repository_action_secret.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccRepositoryActionSecretResourceImport(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}
	testAccPreCheck(t)

	name := fmt.Sprintf("write-only-adoption-%d", time.Now().UnixNano())
	client := actionSecretImportClient(t)
	repository, _, err := client.CreateRepo(forgejo.CreateRepoOption{Name: name})
	require.NoError(t, err)
	repositoryID := repository.ID
	t.Cleanup(func() {
		if _, err := client.DeleteRepo(forgejoTestUser, name); err != nil {
			t.Errorf("delete adoption repository: %v", err)
		}
	})
	_, err = client.CreateRepoActionSecret(forgejoTestUser, name, forgejo.CreateSecretOption{
		Name: "WRITE_ONLY_ADOPTED",
		Data: "existing-value",
	})
	require.NoError(t, err)

	config := func(version string) string {
		return actionSecretImportRequirements() + providerConfig + fmt.Sprintf(`
resource "forgejo_repository_action_secret" "adopted" {
	repository_id   = %d
	name            = "WRITE_ONLY_ADOPTED"
	data_wo         = "adopted-value"
	%s
}`, repositoryID, version)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ResourceName:       "forgejo_repository_action_secret.adopted",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateId:      fmt.Sprintf("%d/WRITE_ONLY_ADOPTED", repositoryID),
				ImportStateCheck:   actionSecretImportImportCheck(t, "repository_id", fmt.Sprint(repositoryID)),
				Config:             config(""),
			},
			{
				Config:             config(""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: config("data_wo_version = 1"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("forgejo_repository_action_secret.adopted", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("forgejo_repository_action_secret.adopted", "data_wo_version", "1"),
			},
		},
	})
}

func actionSecretImportClient(t *testing.T) *forgejo.Client {
	t.Helper()
	client, err := forgejo.NewClient(
		forgejoTestHost,
		forgejo.SetToken(os.Getenv("FORGEJO_API_TOKEN")),
	)
	require.NoError(t, err)
	return client
}

func actionSecretImportImportCheck(t *testing.T, parentAttribute, parentValue string) resource.ImportStateCheckFunc {
	t.Helper()
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected one imported resource, got %d", len(states))
		}
		if got := states[0].Attributes[parentAttribute]; got != parentValue {
			return fmt.Errorf("expected %s %q, got %q", parentAttribute, parentValue, got)
		}
		if got := states[0].Attributes["name"]; got != "WRITE_ONLY_ADOPTED" {
			return fmt.Errorf("expected imported secret name, got %q", got)
		}
		return nil
	}
}

// actionSecretImportRequirements declares the provider source explicitly: a
// test that starts with an import has no earlier step to initialise the
// provider, and Terraform would otherwise look for hashicorp/forgejo.
func actionSecretImportRequirements() string {
	namespace := os.Getenv("TF_ACC_PROVIDER_NAMESPACE")
	if namespace == "" {
		namespace = "hashicorp"
	}
	return fmt.Sprintf(`terraform {
	required_providers {
		forgejo = {
			source = "%s/forgejo"
		}
	}
}
`, namespace)
}
