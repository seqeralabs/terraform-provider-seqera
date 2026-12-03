package hooks

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func budgetBeforeRequest(t *testing.T, opID, url string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	out, err := (&BudgetReadHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: opID}}, req)
	if err != nil {
		t.Fatalf("BeforeRequest: %v", err)
	}
	return out
}

func budgetAfterSuccess(t *testing.T, req *http.Request, status int, body string) (*http.Response, error) {
	t.Helper()
	res := &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Request:    req,
	}
	return (&BudgetReadHook{}).AfterSuccess(AfterSuccessContext{HookContext: HookContext{OperationID: budgetOpFromRequest(req)}}, res)
}

// budgetOpFromRequest recovers the operation id of a rewritten request, so the
// tests can chain BeforeRequest and AfterSuccess.
func budgetOpFromRequest(req *http.Request) string {
	target, ok := req.Context().Value(budgetReadTargetKey{}).(*budgetReadTarget)
	if !ok {
		return "Other"
	}
	return map[budgetScope]string{
		budgetScopeOrg:       "DescribeOrgBudget",
		budgetScopeWorkspace: "DescribeWorkspaceBudget",
		budgetScopeMember:    "DescribeWorkspaceBudgetMember",
		budgetScopeAgent:     "DescribeWorkspaceBudgetAgent",
	}[target.scope]
}

func readBudget(t *testing.T, res *http.Response) (int64, string) {
	t.Helper()
	var body struct {
		Amount int64  `json:"amount"`
		Type   string `json:"type"`
	}
	raw, _ := io.ReadAll(res.Body)
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("reshaped body %q: %v", raw, err)
	}
	return body.Amount, body.Type
}

func TestBudgetReadHook_BeforeRequestRewritesPath(t *testing.T) {
	tests := []struct {
		name, opID, url, want string
	}{
		{"org", "DescribeOrgBudget", "https://api.example.com/orgs/1/budgets/CPU_HOURS", "/orgs/1/budgets"},
		{"workspace", "DescribeWorkspaceBudget", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS", "/orgs/1/workspaces/2/budgets"},
		{"member", "DescribeWorkspaceBudgetMember", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS/holders/USER/42", "/orgs/1/workspaces/2/budgets"},
		{"agent", "DescribeWorkspaceBudgetAgent", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS/holders/AGENT/abc123", "/orgs/1/workspaces/2/agents/abc123/budgets"},
		{"base path prefix kept", "DescribeOrgBudget", "https://seqera.example.com/api/orgs/1/budgets/CPU_HOURS", "/api/orgs/1/budgets"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := budgetBeforeRequest(t, tt.opID, tt.url)
			if out.URL.Path != tt.want {
				t.Errorf("path = %q, want %q", out.URL.Path, tt.want)
			}
			if out.URL.Host != "api.example.com" && out.URL.Host != "seqera.example.com" {
				t.Errorf("host changed: %q", out.URL.Host)
			}
		})
	}
}

func TestBudgetReadHook_BeforeRequestIsIdempotentOnRetry(t *testing.T) {
	first := budgetBeforeRequest(t, "DescribeWorkspaceBudget", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS")
	second, err := (&BudgetReadHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: "DescribeWorkspaceBudget"}}, first)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if second.URL.Path != "/orgs/1/workspaces/2/budgets" {
		t.Errorf("retry rewrote again: %q", second.URL.Path)
	}
}

func TestBudgetReadHook_IgnoresOtherOperations(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://api.example.com/orgs/1/budgets", nil)
	out, err := (&BudgetReadHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: "ListBudgets"}}, req)
	if err != nil || out != req {
		t.Fatalf("BeforeRequest changed a ListBudgets request: %v", err)
	}
	body := `{"organization":[]}`
	res := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(body)), Request: req}
	got, err := (&BudgetReadHook{}).AfterSuccess(AfterSuccessContext{HookContext: HookContext{OperationID: "ListBudgets"}}, res)
	if err != nil || got.StatusCode != 200 {
		t.Fatalf("AfterSuccess changed a ListBudgets response: %v", err)
	}
	raw, _ := io.ReadAll(got.Body)
	if string(raw) != body {
		t.Errorf("body changed: %q", raw)
	}
}

func TestBudgetReadHook_BeforeRequestRejectsUnexpectedPath(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://api.example.com/orgs/1/other/CPU_HOURS", nil)
	if _, err := (&BudgetReadHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: "DescribeOrgBudget"}}, req); err == nil {
		t.Fatal("expected an error for a path that does not match the operation")
	}
}

const orgBudgetsBody = `{
  "organization": [
    {"type": "CPU_HOURS", "amount": 5000, "used": 12.5, "remaining": 4987.5, "exceeded": false, "countingFrom": "2026-12-01T00:00:00Z", "updatedAt": "2026-12-02T10:00:00Z"},
    {"type": "TOKENS", "amount": null, "used": 300, "remaining": null, "exceeded": false, "countingFrom": null, "updatedAt": null}
  ],
  "workspaces": [
    {"workspaceId": 2, "budgets": [{"type": "TOKENS", "amount": 99}]}
  ]
}`

const workspaceBudgetsBody = `{
  "workspace": [
    {"type": "CPU_HOURS", "amount": null, "used": 1},
    {"type": "TOKENS", "amount": 1000000, "used": 5}
  ],
  "holders": [
    {"holderId": "42", "holderType": "USER", "name": "alice", "budgets": [
      {"type": "CPU_HOURS", "amount": 100},
      {"type": "TOKENS", "amount": null}
    ]},
    {"holderId": "7", "holderType": "AGENT", "name": "triage", "budgets": [
      {"type": "CPU_HOURS", "amount": 7}
    ]}
  ]
}`

const agentBudgetsBody = `{
  "budgets": [
    {"type": "CPU_HOURS", "amount": 0, "used": 0},
    {"type": "TOKENS", "amount": null, "used": 0}
  ]
}`

func TestBudgetReadHook_ReshapesMatchingBudget(t *testing.T) {
	tests := []struct {
		name, opID, url, body string
		wantAmount            int64
		wantType              string
	}{
		{"org", "DescribeOrgBudget", "https://api.example.com/orgs/1/budgets/CPU_HOURS", orgBudgetsBody, 5000, "CPU_HOURS"},
		{"workspace", "DescribeWorkspaceBudget", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS", workspaceBudgetsBody, 1000000, "TOKENS"},
		{"member", "DescribeWorkspaceBudgetMember", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS/holders/USER/42", workspaceBudgetsBody, 100, "CPU_HOURS"},
		{"agent zero amount", "DescribeWorkspaceBudgetAgent", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS/holders/AGENT/abc", agentBudgetsBody, 0, "CPU_HOURS"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := budgetBeforeRequest(t, tt.opID, tt.url)
			res, err := budgetAfterSuccess(t, req, 200, tt.body)
			if err != nil {
				t.Fatalf("AfterSuccess: %v", err)
			}
			if res.StatusCode != 200 {
				t.Fatalf("status = %d, want 200", res.StatusCode)
			}
			if ct := res.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			amount, budgetType := readBudget(t, res)
			if amount != tt.wantAmount || budgetType != tt.wantType {
				t.Errorf("got %d %s, want %d %s", amount, budgetType, tt.wantAmount, tt.wantType)
			}
		})
	}
}

func TestBudgetReadHook_NotFound(t *testing.T) {
	tests := []struct {
		name, opID, url, body string
	}{
		{"org null amount", "DescribeOrgBudget", "https://api.example.com/orgs/1/budgets/TOKENS", orgBudgetsBody},
		{"org type missing", "DescribeOrgBudget", "https://api.example.com/orgs/1/budgets/CPU_HOURS", `{"organization":[]}`},
		{"workspace null amount", "DescribeWorkspaceBudget", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS", workspaceBudgetsBody},
		{"member null amount", "DescribeWorkspaceBudgetMember", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS/holders/USER/42", workspaceBudgetsBody},
		{"member missing", "DescribeWorkspaceBudgetMember", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS/holders/USER/43", workspaceBudgetsBody},
		{"member id held by an agent", "DescribeWorkspaceBudgetMember", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS/holders/USER/7", workspaceBudgetsBody},
		{"member no holders", "DescribeWorkspaceBudgetMember", "https://api.example.com/orgs/1/workspaces/2/budgets/CPU_HOURS/holders/USER/42", `{"workspace":[]}`},
		{"agent null amount", "DescribeWorkspaceBudgetAgent", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS/holders/AGENT/abc", agentBudgetsBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := budgetBeforeRequest(t, tt.opID, tt.url)
			res, err := budgetAfterSuccess(t, req, 200, tt.body)
			if err != nil {
				t.Fatalf("AfterSuccess: %v", err)
			}
			if res.StatusCode != 404 {
				t.Fatalf("status = %d, want 404", res.StatusCode)
			}
			raw, _ := io.ReadAll(res.Body)
			var msg struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(raw, &msg); err != nil || msg.Message == "" {
				t.Errorf("404 body %q is not an ErrorResponse", raw)
			}
		})
	}
}

func TestBudgetReadHook_PassesErrorsThrough(t *testing.T) {
	// Missing workspace or agent, or budgets not enabled: Platform answers 404
	// (or 403, which GenericResourceErrorHook turns into 404 for Describe*).
	for _, status := range []int{403, 404, 500} {
		req := budgetBeforeRequest(t, "DescribeWorkspaceBudgetAgent", "https://api.example.com/orgs/1/workspaces/2/budgets/TOKENS/holders/AGENT/gone")
		body := `{"message":"Not found"}`
		res, err := budgetAfterSuccess(t, req, status, body)
		if err != nil {
			t.Fatalf("status %d: %v", status, err)
		}
		if res.StatusCode != status {
			t.Errorf("status = %d, want %d", res.StatusCode, status)
		}
		raw, _ := io.ReadAll(res.Body)
		if string(raw) != body {
			t.Errorf("status %d: body changed to %q", status, raw)
		}
	}
}

func TestBudgetReadHook_InvalidJSONIsAnError(t *testing.T) {
	req := budgetBeforeRequest(t, "DescribeOrgBudget", "https://api.example.com/orgs/1/budgets/CPU_HOURS")
	if _, err := budgetAfterSuccess(t, req, 200, `not json`); err == nil {
		t.Fatal("expected an error for an undecodable body")
	}
}
