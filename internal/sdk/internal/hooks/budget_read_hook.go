package hooks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

/*
Budget Read Hook

Platform has no endpoint that returns a single budget: budgets are only listed,
together with their usage. overlays/budgets.yaml therefore declares a synthetic
GET per budget resource that mirrors the resource's PUT path, for example
GET /orgs/{orgId}/budgets/{type}. This hook turns those synthetic reads into
real calls:

  - BeforeRequest rewrites the request to the list or describe endpoint that
    holds the budget and remembers which budget was asked for.
  - AfterSuccess picks the entry of that type (and holder) from the response
    and replaces the body with the single budget, {"amount": N, "type": "T"}.
    When the entry is missing or its amount is null (no budget set) it answers
    404, so a budget removed outside Terraform drops from the state and is
    planned for re-creation.

	synthetic operation             real request
	DescribeOrgBudget               GET /orgs/{orgId}/budgets
	DescribeWorkspaceBudget         GET /orgs/{orgId}/workspaces/{workspaceId}/budgets
	DescribeWorkspaceBudgetMember   GET /orgs/{orgId}/workspaces/{workspaceId}/budgets  (holders[USER, userId])
	DescribeWorkspaceBudgetAgent    GET /orgs/{orgId}/workspaces/{workspaceId}/agents/{agentId}/budgets

The month query parameter is left out, so the lists cover the current month.

REMOVAL: this hook exists only because Platform lacks per-budget GET endpoints.
When it publishes them, bind them as the resources' #read operations in
overlays/budgets.yaml, delete the synthetic GETs there, delete this file and its
test, and drop its registration in registration.go and its .genignore entries.
*/

type budgetScope int

const (
	budgetScopeOrg budgetScope = iota
	budgetScopeWorkspace
	budgetScopeMember
	budgetScopeAgent
)

// budgetReadOperations maps each synthetic read operation to its scope and to
// the literal segments of its path, "{}" standing for a parameter. The path is
// matched from its end, so a base URL with a path prefix (/api) is kept.
var budgetReadOperations = map[string]struct {
	scope    budgetScope
	segments []string
}{
	"DescribeOrgBudget":             {budgetScopeOrg, []string{"orgs", "{}", "budgets", "{}"}},
	"DescribeWorkspaceBudget":       {budgetScopeWorkspace, []string{"orgs", "{}", "workspaces", "{}", "budgets", "{}"}},
	"DescribeWorkspaceBudgetMember": {budgetScopeMember, []string{"orgs", "{}", "workspaces", "{}", "budgets", "{}", "holders", "USER", "{}"}},
	"DescribeWorkspaceBudgetAgent":  {budgetScopeAgent, []string{"orgs", "{}", "workspaces", "{}", "budgets", "{}", "holders", "AGENT", "{}"}},
}

// budgetReadTarget is the budget a synthetic read asked for.
type budgetReadTarget struct {
	scope       budgetScope
	orgID       string
	workspaceID string
	budgetType  string
	holderID    string
}

type budgetReadTargetKey struct{}

// BudgetReadHook serves the synthetic budget read operations from the real
// list and describe endpoints.
type BudgetReadHook struct{}

var (
	_ beforeRequestHook = (*BudgetReadHook)(nil)
	_ afterSuccessHook  = (*BudgetReadHook)(nil)
)

// BeforeRequest implements the beforeRequestHook interface.
func (h *BudgetReadHook) BeforeRequest(hookCtx BeforeRequestContext, req *http.Request) (*http.Request, error) {
	op, ok := budgetReadOperations[hookCtx.OperationID]
	if !ok || req == nil || req.URL == nil {
		return req, nil
	}
	// A retry hands back the request this hook already rewrote.
	if _, done := req.Context().Value(budgetReadTargetKey{}).(*budgetReadTarget); done {
		return req, nil
	}

	segments := strings.Split(strings.TrimSuffix(req.URL.Path, "/"), "/")
	if len(segments) < len(op.segments) {
		return nil, fmt.Errorf("budget read: unexpected path %q", req.URL.Path)
	}
	prefix := segments[:len(segments)-len(op.segments)]
	params := make([]string, 0, 4)
	for i, want := range op.segments {
		got := segments[len(prefix)+i]
		switch {
		case want == "{}":
			params = append(params, got)
		case got != want:
			return nil, fmt.Errorf("budget read: unexpected path %q", req.URL.Path)
		}
	}

	target := &budgetReadTarget{scope: op.scope, orgID: params[0]}
	var real []string
	switch op.scope {
	case budgetScopeOrg:
		target.budgetType = params[1]
		real = []string{"orgs", target.orgID, "budgets"}
	case budgetScopeWorkspace, budgetScopeMember:
		target.workspaceID, target.budgetType = params[1], params[2]
		if op.scope == budgetScopeMember {
			target.holderID = params[3]
		}
		real = []string{"orgs", target.orgID, "workspaces", target.workspaceID, "budgets"}
	case budgetScopeAgent:
		target.workspaceID, target.budgetType, target.holderID = params[1], params[2], params[3]
		real = []string{"orgs", target.orgID, "workspaces", target.workspaceID, "agents", target.holderID, "budgets"}
	}

	out := req.Clone(context.WithValue(req.Context(), budgetReadTargetKey{}, target))
	out.URL.Path = strings.Join(append(append([]string{}, prefix...), real...), "/")
	out.URL.RawPath = ""
	out.URL.RawQuery = ""
	return out, nil
}

// budgetEntry is the part of a BudgetAndUsage the read needs.
type budgetEntry struct {
	Type   string `json:"type"`
	Amount *int64 `json:"amount"`
}

// AfterSuccess implements the afterSuccessHook interface.
func (h *BudgetReadHook) AfterSuccess(hookCtx AfterSuccessContext, res *http.Response) (*http.Response, error) {
	if _, ok := budgetReadOperations[hookCtx.OperationID]; !ok || res == nil || res.Request == nil {
		return res, nil
	}
	target, ok := res.Request.Context().Value(budgetReadTargetKey{}).(*budgetReadTarget)
	if !ok || res.StatusCode != http.StatusOK {
		return res, nil
	}

	raw, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("budget read: reading response: %w", err)
	}

	entries, err := budgetEntries(target, raw)
	if err != nil {
		return nil, fmt.Errorf("budget read: decoding response of %s: %w", res.Request.URL.Path, err)
	}

	for _, e := range entries {
		if e.Type != target.budgetType {
			continue
		}
		if e.Amount == nil {
			break
		}
		body := `{"amount":` + strconv.FormatInt(*e.Amount, 10) + `,"type":` + strconv.Quote(e.Type) + `}`
		setJSONBody(res, http.StatusOK, body)
		return res, nil
	}

	setJSONBody(res, http.StatusNotFound, `{"message":"No `+target.budgetType+` budget is set"}`)
	return res, nil
}

// budgetEntries returns the budgets of the target's scope (and holder) from
// the body of the real list or describe response.
func budgetEntries(target *budgetReadTarget, raw []byte) ([]budgetEntry, error) {
	switch target.scope {
	case budgetScopeOrg:
		var body struct {
			Organization []budgetEntry `json:"organization"`
		}
		err := json.Unmarshal(raw, &body)
		return body.Organization, err
	case budgetScopeWorkspace:
		var body struct {
			Workspace []budgetEntry `json:"workspace"`
		}
		err := json.Unmarshal(raw, &body)
		return body.Workspace, err
	case budgetScopeMember:
		var body struct {
			Holders []struct {
				HolderID   string        `json:"holderId"`
				HolderType string        `json:"holderType"`
				Budgets    []budgetEntry `json:"budgets"`
			} `json:"holders"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		for _, holder := range body.Holders {
			if holder.HolderType == "USER" && holder.HolderID == target.holderID {
				return holder.Budgets, nil
			}
		}
		return nil, nil
	case budgetScopeAgent:
		var body struct {
			Budgets []budgetEntry `json:"budgets"`
		}
		err := json.Unmarshal(raw, &body)
		return body.Budgets, err
	}
	return nil, fmt.Errorf("unknown budget scope %d", target.scope)
}

func setJSONBody(res *http.Response, status int, body string) {
	res.StatusCode = status
	res.Status = fmt.Sprintf("%d %s", status, http.StatusText(status))
	res.Body = io.NopCloser(bytes.NewBufferString(body))
	res.ContentLength = int64(len(body))
	if res.Header == nil {
		res.Header = http.Header{}
	}
	res.Header.Set("Content-Type", "application/json")
	res.Header.Del("Content-Length")
}
