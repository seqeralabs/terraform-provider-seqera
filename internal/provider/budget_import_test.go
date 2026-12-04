package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func runBudgetImport(t *testing.T, r resource.Resource, id string) *resource.ImportStateResponse {
	t.Helper()
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	resp := &resource.ImportStateResponse{State: tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}}
	r.(resource.ResourceWithImportState).ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
	return resp
}

func budgetStateInt(t *testing.T, resp *resource.ImportStateResponse, attr string) int64 {
	t.Helper()
	var v types.Int64
	if d := resp.State.GetAttribute(context.Background(), path.Root(attr), &v); d.HasError() {
		t.Fatalf("%s: %v", attr, d)
	}
	return v.ValueInt64()
}

func budgetStateString(t *testing.T, resp *resource.ImportStateResponse, attr string) string {
	t.Helper()
	var v types.String
	if d := resp.State.GetAttribute(context.Background(), path.Root(attr), &v); d.HasError() {
		t.Fatalf("%s: %v", attr, d)
	}
	return v.ValueString()
}

func TestBudgetSlashImport(t *testing.T) {
	ctx := context.Background()
	wrapped := map[string]resource.Resource{}
	for _, newResource := range (&AuthValidatingProvider{SeqeraProvider: &SeqeraProvider{}}).Resources(ctx) {
		r := newResource()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "seqera"}, &meta)
		wrapped[meta.TypeName] = r
	}

	t.Run("org", func(t *testing.T) {
		resp := runBudgetImport(t, wrapped["seqera_org_budget"], "1234/CPU_HOURS")
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		if budgetStateInt(t, resp, "org_id") != 1234 || budgetStateString(t, resp, "type") != "CPU_HOURS" {
			t.Error("wrong state")
		}
	})

	t.Run("workspace", func(t *testing.T) {
		resp := runBudgetImport(t, wrapped["seqera_workspace_budget"], "1234/5678/TOKENS")
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		if budgetStateInt(t, resp, "workspace_id") != 5678 || budgetStateString(t, resp, "type") != "TOKENS" {
			t.Error("wrong state")
		}
	})

	t.Run("member", func(t *testing.T) {
		resp := runBudgetImport(t, wrapped["seqera_workspace_budget_member"], "1/2/42/TOKENS")
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		if budgetStateInt(t, resp, "org_id") != 1 || budgetStateInt(t, resp, "workspace_id") != 2 || budgetStateInt(t, resp, "user_id") != 42 {
			t.Error("wrong state")
		}
	})

	t.Run("agent", func(t *testing.T) {
		resp := runBudgetImport(t, wrapped["seqera_workspace_budget_agent"], "1/2/3fG7hJ/CPU_HOURS")
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		if budgetStateString(t, resp, "agent_id") != "3fG7hJ" || budgetStateString(t, resp, "type") != "CPU_HOURS" {
			t.Error("wrong state")
		}
	})

	t.Run("JSON still accepted", func(t *testing.T) {
		resp := runBudgetImport(t, wrapped["seqera_workspace_budget"], `{"org_id": 1, "workspace_id": 2, "type": "TOKENS"}`)
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		if budgetStateInt(t, resp, "workspace_id") != 2 {
			t.Error("wrong state")
		}
	})

	for _, tc := range []struct{ name, resource, id, want string }{
		{"too few parts", "seqera_workspace_budget", "1234/CPU_HOURS", "<org_id>/<workspace_id>/<type>"},
		{"too many parts", "seqera_org_budget", "1/CPU_HOURS/x", "<org_id>/<type>"},
		{"not a number", "seqera_workspace_budget_member", "1/2/alice/TOKENS", "user_id must be a number"},
		{"bad type", "seqera_org_budget", "1/GPU_HOURS", "type must be one of CPU_HOURS, TOKENS"},
		{"empty agent", "seqera_workspace_budget_agent", "1/2//TOKENS", "agent_id is empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := runBudgetImport(t, wrapped[tc.resource], tc.id)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an error")
			}
			if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, tc.want) {
				t.Errorf("error %q does not mention %q", detail, tc.want)
			}
		})
	}
}

func TestBudgetSlashImportKeepsConfigure(t *testing.T) {
	r := withBudgetSlashImport([]func() resource.Resource{NewOrgBudgetResource})[0]()
	if _, ok := r.(resource.ResourceWithConfigure); !ok {
		t.Fatal("wrapper lost Configure")
	}
	if _, ok := r.(orgBudgetSlashImport); !ok {
		t.Fatalf("got %T, want orgBudgetSlashImport", r)
	}
}
