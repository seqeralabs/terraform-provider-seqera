# Cap the Co-Scientist tokens used in a workspace, per calendar month (UTC).
# Requires the organization owner role.
resource "seqera_workspace_budget" "tokens" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  type         = "TOKENS"
  amount       = 20000000
  reason       = "Research team token allocation"
}
