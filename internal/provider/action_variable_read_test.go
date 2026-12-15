package provider

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestRepositoryActionVariableReadRemovesMissingVariable(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/api/v1/repositories/7":
			fmt.Fprint(w, `{"id":7,"name":"captain","owner":{"login":"example-org"}}`)
		case "/api/v1/repos/example-org/captain/actions/variables/CAPTAIN_RUNNER":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"message":"variable not found"}`)
		default:
			http.Error(w, "unexpected endpoint: "+req.URL.Path, http.StatusInternalServerError)
		}
	})

	r := &repositoryActionVariableResource{client: client}
	state := actionVariableTestState(t, r)
	data := repositoryActionVariableResourceModel{
		RepositoryID: types.Int64Value(7),
		Name:         types.StringValue("CAPTAIN_RUNNER"),
		Data:         types.StringValue("linux"),
	}
	require.False(t, state.Set(t.Context(), &data).HasError())

	response := resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.True(t, response.State.Raw.IsNull())
}

func TestRepositoryActionVariableReadRefreshesValue(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/api/v1/repositories/7":
			fmt.Fprint(w, `{"id":7,"name":"captain","owner":{"login":"example-org"}}`)
		case "/api/v1/repos/example-org/captain/actions/variables/captain_runner":
			fmt.Fprint(w, `{"owner_id":0,"repo_id":7,"name":"CAPTAIN_RUNNER","data":"updated"}`)
		default:
			http.Error(w, "unexpected endpoint: "+req.URL.Path, http.StatusInternalServerError)
		}
	})

	r := &repositoryActionVariableResource{client: client}
	state := actionVariableTestState(t, r)
	data := repositoryActionVariableResourceModel{
		RepositoryID: types.Int64Value(7),
		Name:         types.StringValue("captain_runner"),
		Data:         types.StringValue("old"),
	}
	require.False(t, state.Set(t.Context(), &data).HasError())

	response := resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.False(t, response.State.Raw.IsNull())

	var refreshed repositoryActionVariableResourceModel
	require.False(t, response.State.Get(t.Context(), &refreshed).HasError())
	require.Equal(t, int64(7), refreshed.RepositoryID.ValueInt64())
	require.Equal(t, "captain_runner", refreshed.Name.ValueString())
	require.Equal(t, "updated", refreshed.Data.ValueString())
}

func TestRepositoryActionVariableReadPreservesStateOnError(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/api/v1/repositories/7":
			fmt.Fprint(w, `{"id":7,"name":"captain","owner":{"login":"example-org"}}`)
		case "/api/v1/repos/example-org/captain/actions/variables/CAPTAIN_RUNNER":
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"message":"internal error"}`)
		default:
			http.Error(w, "unexpected endpoint: "+req.URL.Path, http.StatusInternalServerError)
		}
	})

	r := &repositoryActionVariableResource{client: client}
	state := actionVariableTestState(t, r)
	data := repositoryActionVariableResourceModel{
		RepositoryID: types.Int64Value(7),
		Name:         types.StringValue("CAPTAIN_RUNNER"),
		Data:         types.StringValue("linux"),
	}
	require.False(t, state.Set(t.Context(), &data).HasError())

	response := resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, &response)
	require.True(t, response.Diagnostics.HasError())
	require.True(t, state.Raw.Equal(response.State.Raw))
}

func TestOrganizationActionVariableReadRemovesMissingVariable(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.URL.Path != "/api/v1/orgs/example-org/actions/variables/CAPTAIN_RUNNER" {
			http.Error(w, "unexpected endpoint: "+req.URL.Path, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"variable not found"}`)
	})

	r := &organizationActionVariableResource{client: client}
	state := actionVariableTestState(t, r)
	data := organizationActionVariableResourceModel{
		Organization:   types.StringValue("example-org"),
		OrganizationID: types.Int64Value(0),
		Name:           types.StringValue("CAPTAIN_RUNNER"),
		Data:           types.StringValue("linux"),
	}
	require.False(t, state.Set(t.Context(), &data).HasError())

	response := resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.True(t, response.State.Raw.IsNull())
}

func TestOrganizationActionVariableReadRefreshesValue(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.URL.Path != "/api/v1/orgs/example-org/actions/variables/captain_runner" {
			http.Error(w, "unexpected endpoint: "+req.URL.Path, http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, `{"owner_id":3,"repo_id":0,"name":"CAPTAIN_RUNNER","data":"updated"}`)
	})

	r := &organizationActionVariableResource{client: client}
	state := actionVariableTestState(t, r)
	data := organizationActionVariableResourceModel{
		Organization:   types.StringValue("example-org"),
		OrganizationID: types.Int64Value(0),
		Name:           types.StringValue("captain_runner"),
		Data:           types.StringValue("old"),
	}
	require.False(t, state.Set(t.Context(), &data).HasError())

	response := resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.False(t, response.State.Raw.IsNull())

	var refreshed organizationActionVariableResourceModel
	require.False(t, response.State.Get(t.Context(), &refreshed).HasError())
	require.Equal(t, "example-org", refreshed.Organization.ValueString())
	require.Equal(t, int64(0), refreshed.OrganizationID.ValueInt64())
	require.Equal(t, "captain_runner", refreshed.Name.ValueString())
	require.Equal(t, "updated", refreshed.Data.ValueString())
}

func TestOrganizationActionVariableReadPreservesStateOnError(t *testing.T) {
	t.Parallel()

	client := actionVariableTestClient(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.URL.Path != "/api/v1/orgs/example-org/actions/variables/CAPTAIN_RUNNER" {
			http.Error(w, "unexpected endpoint: "+req.URL.Path, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"message":"internal error"}`)
	})

	r := &organizationActionVariableResource{client: client}
	state := actionVariableTestState(t, r)
	data := organizationActionVariableResourceModel{
		Organization:   types.StringValue("example-org"),
		OrganizationID: types.Int64Value(0),
		Name:           types.StringValue("CAPTAIN_RUNNER"),
		Data:           types.StringValue("linux"),
	}
	require.False(t, state.Set(t.Context(), &data).HasError())

	response := resource.ReadResponse{State: state}
	r.Read(t.Context(), resource.ReadRequest{State: state}, &response)
	require.True(t, response.Diagnostics.HasError())
	require.True(t, state.Raw.Equal(response.State.Raw))
}
