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

# Add a person to the organization and the workspace, and give them a budget,
# in the same apply. Adding an organization member needs an organization owner
# token. Platform rejects a budget for a user without workspace access, so the
# budget depends on the participant: it is created after it and destroyed first.
resource "seqera_organization_member" "bob" {
  org_id = seqera_orgs.main.org_id
  email  = "bob@example.com"
}

resource "seqera_workspace_participant" "bob" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  member_id    = seqera_organization_member.bob.member_id
  role         = "launch"
}

resource "seqera_workspace_budget_member" "bob_tokens" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  user_id      = seqera_organization_member.bob.user_id
  type         = "TOKENS"
  amount       = 5000000

  depends_on = [seqera_workspace_participant.bob]
}
