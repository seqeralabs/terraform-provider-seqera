package hooks_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk"
	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk/models/operations"
	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk/models/shared"
)

// These tests run the generated SDK's synthetic budget reads against a stub
// Platform that only serves the real list and describe endpoints, to check
// that the hook rewrites the request and that the SDK decodes the reshaped body.

const sdkWorkspaceBudgets = `{
  "workspace": [{"type": "CPU_HOURS", "amount": 800, "used": 1.5, "remaining": 798.5, "exceeded": false}],
  "holders": [
    {"holderId": "42", "holderType": "USER", "budgets": [{"type": "TOKENS", "amount": 2000000, "used": 10}]},
    {"holderId": "agent-1", "holderType": "AGENT", "budgets": [{"type": "TOKENS", "amount": 5}]}
  ]
}`

func budgetStub(t *testing.T, status int) (*sdk.Seqera, func() string) {
	t.Helper()
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Method + " " + r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"Not found"}`))
			return
		}
		switch r.URL.Path {
		case "/orgs/1/budgets":
			_, _ = w.Write([]byte(`{"organization": [{"type": "TOKENS", "amount": 9000000}, {"type": "CPU_HOURS", "amount": null}], "workspaces": []}`))
		case "/orgs/1/workspaces/2/budgets":
			_, _ = w.Write([]byte(sdkWorkspaceBudgets))
		case "/orgs/1/workspaces/2/agents/agent-1/budgets":
			_, _ = w.Write([]byte(`{"budgets": [{"type": "CPU_HOURS", "amount": 12}, {"type": "TOKENS", "amount": null}]}`))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(srv.Close)
	client := sdk.New(sdk.WithServerURL(srv.URL), sdk.WithSecurity(shared.Security{BearerAuth: sdk.Pointer("token")}))
	return client, func() string { return seen }
}

func TestBudgetReadSDK_Found(t *testing.T) {
	client, seen := budgetStub(t, http.StatusOK)
	ctx := context.Background()

	org, err := client.Budgets.DescribeOrgBudget(ctx, operations.DescribeOrgBudgetRequest{OrgID: 1, Type: shared.BudgetTypeTokens})
	if err != nil || org.StatusCode != 200 || org.OrgBudget == nil || *org.OrgBudget.Amount != 9000000 || *org.OrgBudget.Type != shared.BudgetTypeTokens {
		t.Fatalf("org: %v %+v", err, org)
	}
	if seen() != "GET /orgs/1/budgets" {
		t.Errorf("org read hit %q", seen())
	}

	ws, err := client.Budgets.DescribeWorkspaceBudget(ctx, operations.DescribeWorkspaceBudgetRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeCPUHours})
	if err != nil || ws.StatusCode != 200 || *ws.WorkspaceBudget.Amount != 800 {
		t.Fatalf("workspace: %v %+v", err, ws)
	}

	member, err := client.Budgets.DescribeWorkspaceBudgetMember(ctx, operations.DescribeWorkspaceBudgetMemberRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeTokens, UserID: 42})
	if err != nil || member.StatusCode != 200 || *member.WorkspaceBudgetMember.Amount != 2000000 {
		t.Fatalf("member: %v %+v", err, member)
	}
	if seen() != "GET /orgs/1/workspaces/2/budgets" {
		t.Errorf("member read hit %q", seen())
	}

	agent, err := client.Budgets.DescribeWorkspaceBudgetAgent(ctx, operations.DescribeWorkspaceBudgetAgentRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeCPUHours, AgentID: "agent-1"})
	if err != nil || agent.StatusCode != 200 || *agent.WorkspaceBudgetAgent.Amount != 12 {
		t.Fatalf("agent: %v %+v", err, agent)
	}
	if seen() != "GET /orgs/1/workspaces/2/agents/agent-1/budgets" {
		t.Errorf("agent read hit %q", seen())
	}
}

func TestBudgetReadSDK_NotSet(t *testing.T) {
	client, _ := budgetStub(t, http.StatusOK)
	ctx := context.Background()

	org, err := client.Budgets.DescribeOrgBudget(ctx, operations.DescribeOrgBudgetRequest{OrgID: 1, Type: shared.BudgetTypeCPUHours})
	if err != nil || org.StatusCode != 404 {
		t.Fatalf("org with null amount: %v %+v", err, org)
	}
	member, err := client.Budgets.DescribeWorkspaceBudgetMember(ctx, operations.DescribeWorkspaceBudgetMemberRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeTokens, UserID: 43})
	if err != nil || member.StatusCode != 404 {
		t.Fatalf("missing member: %v %+v", err, member)
	}
	agent, err := client.Budgets.DescribeWorkspaceBudgetAgent(ctx, operations.DescribeWorkspaceBudgetAgentRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeTokens, AgentID: "agent-1"})
	if err != nil || agent.StatusCode != 404 {
		t.Fatalf("agent with null amount: %v %+v", err, agent)
	}
}

func TestBudgetReadSDK_ScopeGone(t *testing.T) {
	// A deleted workspace or agent answers 403 or 404; both reach the resource
	// as 404 so it drops from the state.
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound} {
		client, _ := budgetStub(t, status)
		ws, err := client.Budgets.DescribeWorkspaceBudget(context.Background(), operations.DescribeWorkspaceBudgetRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeCPUHours})
		if err != nil || ws.StatusCode != 404 {
			t.Fatalf("status %d: %v %+v", status, err, ws)
		}
	}
}

// The member and agent resources write through overlay-declared paths with a
// literal holder type; they must reach the upstream holder endpoint URLs, and
// DELETE must carry the reason as a query parameter.
func TestBudgetHolderWritesHitUpstreamURLs(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"amount": 5, "type": "TOKENS", "workspaceId": 2}`))
	}))
	defer srv.Close()
	client := sdk.New(sdk.WithServerURL(srv.URL), sdk.WithSecurity(shared.Security{BearerAuth: sdk.Pointer("token")}))
	ctx := context.Background()
	reason := "offboarding"

	if _, err := client.Budgets.UpdateWorkspaceBudgetMember(ctx, operations.UpdateWorkspaceBudgetMemberRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeTokens, UserID: 42, UpdateBudgetRequest: shared.UpdateBudgetRequest{Amount: 5}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Budgets.DeleteWorkspaceBudgetMember(ctx, operations.DeleteWorkspaceBudgetMemberRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeTokens, UserID: 42, Reason: &reason}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Budgets.UpdateWorkspaceBudgetAgent(ctx, operations.UpdateWorkspaceBudgetAgentRequest{OrgID: 1, WorkspaceID: 2, Type: shared.BudgetTypeCPUHours, AgentID: "agent-1", UpdateBudgetRequest: shared.UpdateBudgetRequest{Amount: 5}}); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"PUT /orgs/1/workspaces/2/budgets/TOKENS/holders/USER/42",
		"DELETE /orgs/1/workspaces/2/budgets/TOKENS/holders/USER/42?reason=offboarding",
		"PUT /orgs/1/workspaces/2/budgets/CPU_HOURS/holders/AGENT/agent-1",
	}
	if len(seen) != len(want) {
		t.Fatalf("requests = %v", seen)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("request %d = %q, want %q", i, seen[i], want[i])
		}
	}
}
