package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/stretchr/testify/require"
)

func actionVariableTestClient(t *testing.T, handler http.HandlerFunc) *forgejo.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := forgejo.NewClient(server.URL, forgejo.SetHTTPClient(server.Client()), forgejo.SetForgejoVersion("16.0.3"))
	require.NoError(t, err)
	return client
}

func actionVariableTestState(t *testing.T, r resource.Resource) tfsdk.State {
	t.Helper()
	var schema resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &schema)
	require.False(t, schema.Diagnostics.HasError(), "%v", schema.Diagnostics)
	return tfsdk.State{Schema: schema.Schema}
}

func TestRepositoryActionVariableImportReadsValue(t *testing.T) {
	t.Parallel()

	var variablePath string
	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/api/v1/repos/example/project":
			fmt.Fprint(w, `{"id":7,"name":"project","owner":{"login":"example"}}`)
		default:
			variablePath = req.URL.Path
			fmt.Fprint(w, `{"owner_id":0,"repo_id":7,"name":"CI_RUNNER","data":"docker"}`)
		}
	})
	r := &repositoryActionVariableResource{client: client}
	response := resource.ImportStateResponse{State: actionVariableTestState(t, r)}
	r.ImportState(t.Context(), resource.ImportStateRequest{ID: "example/project/ci_runner"}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.Equal(t, "/api/v1/repos/example/project/actions/variables/ci_runner", variablePath)

	var data repositoryActionVariableResourceModel
	require.False(t, response.State.Get(t.Context(), &data).HasError())
	require.Equal(t, int64(7), data.RepositoryID.ValueInt64())
	require.Equal(t, "ci_runner", data.Name.ValueString())
	require.Equal(t, "docker", data.Data.ValueString())
}

func TestRepositoryActionVariableImportRejectsMalformedID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"", "example", "example/project", "example//NAME", "example/project/NAME/extra"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			r := &repositoryActionVariableResource{}
			response := resource.ImportStateResponse{State: actionVariableTestState(t, r)}
			r.ImportState(t.Context(), resource.ImportStateRequest{ID: id}, &response)
			require.True(t, response.Diagnostics.HasError())
			require.Contains(t, response.Diagnostics.Errors()[0].Detail(), "'owner/repo/name'")
		})
	}
}

func TestRepositoryActionVariableImportReportsMissingVariable(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"not found"}`)
	})
	r := &repositoryActionVariableResource{client: client}
	response := resource.ImportStateResponse{State: actionVariableTestState(t, r)}
	r.ImportState(t.Context(), resource.ImportStateRequest{ID: "example/project/MISSING"}, &response)
	require.True(t, response.Diagnostics.HasError())
	require.Contains(t, response.Diagnostics.Errors()[0].Detail(), "name 'MISSING' not found")
}

func TestOrganizationActionVariableImportReadsValue(t *testing.T) {
	t.Parallel()

	var variablePath string
	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		variablePath = req.URL.Path
		fmt.Fprint(w, `{"owner_id":3,"repo_id":0,"name":"CI_RUNNER","data":"docker"}`)
	})
	r := &organizationActionVariableResource{client: client}
	response := resource.ImportStateResponse{State: actionVariableTestState(t, r)}
	r.ImportState(t.Context(), resource.ImportStateRequest{ID: "example/CI_RUNNER"}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.Equal(t, "/api/v1/orgs/example/actions/variables/CI_RUNNER", variablePath)

	var data organizationActionVariableResourceModel
	require.False(t, response.State.Get(t.Context(), &data).HasError())
	require.Equal(t, "example", data.Organization.ValueString())
	require.Equal(t, int64(0), data.OrganizationID.ValueInt64())
	require.Equal(t, "CI_RUNNER", data.Name.ValueString())
	require.Equal(t, "docker", data.Data.ValueString())
}

func TestOrganizationActionVariableImportRejectsMalformedID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"", "example", "example/", "/NAME", "example/NAME/extra"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			r := &organizationActionVariableResource{}
			response := resource.ImportStateResponse{State: actionVariableTestState(t, r)}
			r.ImportState(t.Context(), resource.ImportStateRequest{ID: id}, &response)
			require.True(t, response.Diagnostics.HasError())
			require.Contains(t, response.Diagnostics.Errors()[0].Detail(), "'organization/name'")
		})
	}
}
