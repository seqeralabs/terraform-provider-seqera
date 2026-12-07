# Cap the CPU hours one member uses in a workspace, per calendar month (UTC).
# Requires the owner or admin role in the workspace.
data "seqera_organization_member" "alice" {
  org_id = seqera_orgs.main.org_id
  email  = "alice@example.com"
}

resource "seqera_workspace_budget_member" "alice_cpu" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  user_id      = data.seqera_organization_member.alice.user_id
  type         = "CPU_HOURS"
  amount       = 2000
  reason       = "Default allowance for research members"
}
