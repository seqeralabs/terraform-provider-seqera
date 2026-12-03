package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Budgets have no id: a budget is addressed by its scope and type. Speakeasy
// generates an import that takes those keys as a JSON object; the wrappers in
// this file also accept the slash-separated form documented for the budget
// resources, for example `1234/5678/CPU_HOURS`. An ID starting with `{` still
// goes to the generated JSON import.
//
// The wrappers embed the generated resources, so every other method is the
// generated one. They are installed by AuthValidatingProvider.Resources; this
// file is hand-written and listed in .genignore.

type budgetImportPart struct {
	attribute string
	isString  bool
}

var budgetTypes = []string{"CPU_HOURS", "TOKENS"}

func importBudgetBySlashID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, generated func(context.Context, resource.ImportStateRequest, *resource.ImportStateResponse), parts ...budgetImportPart) {
	if strings.HasPrefix(strings.TrimSpace(req.ID), "{") {
		generated(ctx, req, resp)
		return
	}

	names := make([]string, 0, len(parts)+1)
	for _, p := range parts {
		names = append(names, "<"+p.attribute+">")
	}
	names = append(names, "<type>")
	format := strings.Join(names, "/")

	fields := strings.Split(req.ID, "/")
	if len(fields) != len(parts)+1 {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected an import ID of the form %s, got %q.", format, req.ID))
		return
	}

	for i, p := range parts {
		value := fields[i]
		if value == "" {
			resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected an import ID of the form %s: %s is empty in %q.", format, p.attribute, req.ID))
			return
		}
		if p.isString {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(p.attribute), value)...)
			continue
		}
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected an import ID of the form %s: %s must be a number, got %q.", format, p.attribute, value))
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(p.attribute), n)...)
	}

	budgetType := fields[len(parts)]
	valid := false
	for _, t := range budgetTypes {
		valid = valid || budgetType == t
	}
	if !valid {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected an import ID of the form %s: type must be one of %s, got %q.", format, strings.Join(budgetTypes, ", "), budgetType))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("type"), budgetType)...)
}

var (
	budgetOrgID       = budgetImportPart{attribute: "org_id"}
	budgetWorkspaceID = budgetImportPart{attribute: "workspace_id"}
	budgetUserID      = budgetImportPart{attribute: "user_id"}
	budgetAgentID     = budgetImportPart{attribute: "agent_id", isString: true}
)

type orgBudgetSlashImport struct{ *OrgBudgetResource }

func (r orgBudgetSlashImport) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importBudgetBySlashID(ctx, req, resp, r.OrgBudgetResource.ImportState, budgetOrgID)
}

type workspaceBudgetSlashImport struct{ *WorkspaceBudgetResource }

func (r workspaceBudgetSlashImport) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importBudgetBySlashID(ctx, req, resp, r.WorkspaceBudgetResource.ImportState, budgetOrgID, budgetWorkspaceID)
}

type workspaceBudgetMemberSlashImport struct{ *WorkspaceBudgetMemberResource }

func (r workspaceBudgetMemberSlashImport) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importBudgetBySlashID(ctx, req, resp, r.WorkspaceBudgetMemberResource.ImportState, budgetOrgID, budgetWorkspaceID, budgetUserID)
}

type workspaceBudgetAgentSlashImport struct{ *WorkspaceBudgetAgentResource }

func (r workspaceBudgetAgentSlashImport) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importBudgetBySlashID(ctx, req, resp, r.WorkspaceBudgetAgentResource.ImportState, budgetOrgID, budgetWorkspaceID, budgetAgentID)
}

// withBudgetSlashImport replaces the constructors of the generated budget
// resources with ones returning the slash-import wrappers.
func withBudgetSlashImport(constructors []func() resource.Resource) []func() resource.Resource {
	out := make([]func() resource.Resource, len(constructors))
	for i, newResource := range constructors {
		out[i] = newResource
		switch newResource().(type) {
		case *OrgBudgetResource:
			out[i] = func() resource.Resource { return orgBudgetSlashImport{&OrgBudgetResource{}} }
		case *WorkspaceBudgetResource:
			out[i] = func() resource.Resource { return workspaceBudgetSlashImport{&WorkspaceBudgetResource{}} }
		case *WorkspaceBudgetMemberResource:
			out[i] = func() resource.Resource { return workspaceBudgetMemberSlashImport{&WorkspaceBudgetMemberResource{}} }
		case *WorkspaceBudgetAgentResource:
			out[i] = func() resource.Resource { return workspaceBudgetAgentSlashImport{&WorkspaceBudgetAgentResource{}} }
		}
	}
	return out
}

// Resources is the generated resource list with the budget import wrappers.
func (p *AuthValidatingProvider) Resources(ctx context.Context) []func() resource.Resource {
	return withBudgetSlashImport(p.SeqeraProvider.Resources(ctx))
}
