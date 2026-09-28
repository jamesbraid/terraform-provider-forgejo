package provider

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestRepositoryRunnerLifecycle(t *testing.T) {
	t.Parallel()
	registered, deleted := false, false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "POST /api/v1/repos/example/project/actions/runners":
			registered = true
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"id":7,"uuid":"runner-uuid","token":"one-time-token"}`)
		case "GET /api/v1/repos/example/project/actions/runners/7":
			fmt.Fprint(w, `{"id":7,"uuid":"runner-uuid","name":"deploy","description":"","ephemeral":false,"labels":[],"status":"offline","version":""}`)
		case "DELETE /api/v1/repos/example/project/actions/runners/7":
			deleted = true
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "unexpected endpoint", http.StatusNotFound)
		}
	}))
	defer server.Close()
	client, err := forgejo.NewClient(server.URL, forgejo.SetHTTPClient(server.Client()), forgejo.SetForgejoVersion("16.0.0"))
	require.NoError(t, err)
	r := &actionRunnerResource{client: client}
	var schema resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &schema)
	model := actionRunnerResourceModel{Scope: types.StringValue("repository"), Owner: types.StringValue("example"), Repository: types.StringValue("project"), Name: types.StringValue("deploy"), Description: types.StringValue(""), Ephemeral: types.BoolValue(false), Labels: types.SetNull(types.StringType)}
	plan := tfsdk.Plan{Schema: schema.Schema}
	require.False(t, plan.Set(t.Context(), &model).HasError())
	created := resource.CreateResponse{State: tfsdk.State{Schema: schema.Schema}}
	r.Create(t.Context(), resource.CreateRequest{Plan: plan}, &created)
	require.False(t, created.Diagnostics.HasError(), created.Diagnostics)
	require.True(t, registered)
	require.False(t, created.State.Get(t.Context(), &model).HasError())
	require.Equal(t, "one-time-token", model.Token.ValueString())
	refreshed := resource.ReadResponse{State: created.State}
	r.Read(t.Context(), resource.ReadRequest{State: created.State}, &refreshed)
	require.False(t, refreshed.Diagnostics.HasError(), refreshed.Diagnostics)
	require.False(t, refreshed.State.Get(t.Context(), &model).HasError())
	require.Equal(t, "one-time-token", model.Token.ValueString())
	var removed resource.DeleteResponse
	r.Delete(t.Context(), resource.DeleteRequest{State: refreshed.State}, &removed)
	require.False(t, removed.Diagnostics.HasError(), removed.Diagnostics)
	require.True(t, deleted)
	imported, err := parseActionRunnerImportID("repository/example/project/7")
	require.NoError(t, err)
	require.Equal(t, "project", imported.Repository.ValueString())
	require.Equal(t, "example", imported.Owner.ValueString())
	for _, id := range []string{"repository//project/7", "repository/example//7", "repository/example/project/0", "repository/example/project/7/extra"} {
		_, err := parseActionRunnerImportID(id)
		require.Error(t, err, id)
	}
}

func TestRepositoryRunnerScopeValidation(t *testing.T) {
	t.Parallel()
	r := &actionRunnerResource{}
	var schema resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &schema)
	for _, test := range []struct {
		scope, owner, repository string
		invalid                  bool
	}{
		{"global", "", "", false}, {"organization", "example", "", false},
		{"repository", "example", "project", false}, {"repository", "", "project", true},
		{"repository", "example", "", true}, {"global", "", "project", true},
		{"organization", "example", "project", true},
	} {
		t.Run(test.scope+"/"+test.owner+"/"+test.repository, func(t *testing.T) {
			model := actionRunnerResourceModel{Scope: types.StringValue(test.scope), Owner: types.StringValue(test.owner), Repository: types.StringValue(test.repository), Labels: types.SetNull(types.StringType)}
			plan := tfsdk.Plan{Schema: schema.Schema}
			require.False(t, plan.Set(t.Context(), &model).HasError())
			var response resource.ValidateConfigResponse
			r.ValidateConfig(t.Context(), resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schema.Schema, Raw: plan.Raw}}, &response)
			require.Equal(t, test.invalid, response.Diagnostics.HasError(), response.Diagnostics)
		})
	}
}
