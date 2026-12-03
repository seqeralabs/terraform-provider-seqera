# Cap the Co-Scientist tokens the runs of one agent use, per calendar month (UTC).
# Requires the owner or admin role in the workspace.
resource "seqera_workspace_budget_agent" "triage_tokens" {
  org_id       = seqera_orgs.main.org_id
  workspace_id = seqera_workspace.research.id
  agent_id     = seqera_agent.triage.id
  type         = "TOKENS"
  amount       = 5000000
  reason       = "Run triage agent allowance"
}
