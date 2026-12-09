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

# Add a person to the workspace and give them a budget in the same apply.
# Referencing the participant's user_id creates the budget after the
# participant (Platform rejects a budget for a user without workspace access)
# and destroys it first.
resource "seqera_workspace_participant" "bob" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  email        = "bob@example.com"
  role         = "launch"
}

resource "seqera_workspace_budget_member" "bob_tokens" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  user_id      = seqera_workspace_participant.bob.user_id
  type         = "TOKENS"
  amount       = 5000000
}
