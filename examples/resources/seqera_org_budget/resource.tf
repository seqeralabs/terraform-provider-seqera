# Cap the CPU hours of pipeline runs and Studios in all the workspaces of the
# organization together, per calendar month (UTC). Requires the organization
# owner role.
resource "seqera_org_budget" "cpu" {
  org_id = seqera_orgs.main.org_id
  type   = "CPU_HOURS"
  amount = 50000
  reason = "FY27 compute allocation"
}
