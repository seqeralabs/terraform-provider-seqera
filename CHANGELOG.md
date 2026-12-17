# Unreleased

BUG FIXES:

- **Destroying a per-platform compute environment no longer fails when it turns `INVALID` during the deletion.** Since v0.48.0, the destroy of `seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce`, `seqera_slurm_ce` and `seqera_managed_compute_ce` failed as soon as the compute environment was `ERRORED` or `INVALID`. Seqera Platform can mark a compute environment `INVALID` while it is still deleting it, for example when its credentials are deleted at the same time. The destroy now keeps waiting in that case and fails only on `ERRORED`, where a failed deletion ends. When Seqera Platform gives no reason for the failure, the error now says so instead of ending with an empty message.

# v0.48.0

FEATURES:

- **Wave retention period on `seqera_orgs`.** New optional `wave_retention_seconds`: how long Wave keeps the organization's container data, in seconds. The minimum is one day (`86400`), enforced at `terraform validate`. Leaving it unset keeps the data indefinitely, and removing it from the configuration of an existing organization clears the retention period. A retention period set outside Terraform, for example in the Platform UI, is cleared on the next apply unless the configuration sets it; to keep managing it outside Terraform, add `lifecycle { ignore_changes = [wave_retention_seconds] }` to the `seqera_orgs` resource.
- **Workload Identity bindings on compute environments and data links.** New optional `workload_identity_binding_id` on `seqera_compute_env` and `seqera_data_link`: for Platform's multi-binding Workload Identity credentials, the id of the binding (`keys.bindings[].id`) the resource acts as. Platform fills it in when the credentials have one binding for the cloud, and requires it when they have more. On `seqera_compute_env`, changing it forces replacement. `seqera_data_link` also reports the binding of each credential in `credentials[].binding_id` and `binding_name`, and the `seqera_data_links` data source can filter on `workload_identity_binding_id`. These credentials are behind a Platform feature flag and cannot be created with this provider yet.

BUG FIXES:

- **Destroying a compute environment whose deletion fails no longer waits for the 15-minute timeout.** When Seqera Platform cannot delete a compute environment, for example because disposing of its cloud resources fails, the compute environment moves to `ERRORED` or `INVALID`. The provider kept polling until it timed out. Destroying `seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce`, `seqera_slurm_ce` or `seqera_managed_compute_ce` now fails as soon as that happens, with Platform's message. The compute environment stays in the Terraform state. Fix the cause, for example the credentials, and destroy again to retry removing its cloud resources. Otherwise force-delete it in Seqera Platform, which leaves its cloud resources behind for you to clean up; the next plan then drops it from the Terraform state. `seqera_compute_env` and the deprecated `seqera_aws_compute_env` are unchanged: they keep waiting, and a compute environment force-deleted in Seqera Platform must be removed from their state with `terraform state rm`. Prefer the per-platform resources above.
- **A `seqera_slurm_ce` deleted outside Terraform now drops out of the Terraform state.** Seqera Platform keeps returning a deleted compute environment, flagged `deleted`, so the next plan kept the resource and every destroy then failed. Like the other per-platform compute environment resources, the next plan now drops it from the state, and the next apply recreates it if it is still in the configuration. The read-only `deleted` attribute is removed from `seqera_slurm_ce`.
- **Updating a `seqera_orgs` in place no longer replaces the resources that reference its `org_id`.** Every in-place update of an organization, for example a new `description`, planned `org_id`, `member_id` and `member_role` as known after apply. Resources whose `org_id` forces replacement, such as `seqera_custom_role`, `seqera_service_account`, `seqera_org_budget`, the workspace budget and settings resources and the organization and workspace member resources, were then planned for replacement when they took `org_id` from `seqera_orgs`. These attributes never change once the organization exists, so plans now keep their current values.
- **`seqera_custom_role` no longer plans a change when `permissions` is in a different order.** Platform returns a role's permissions in the order they were granted, with new ones added at the end, so a configuration listing them in any other order, for example alphabetically, planned an in-place update on every plan that never converged. `permissions` is now a set: its order is ignored, and adding or removing a permission still plans a change. Existing state is upgraded automatically on the next plan, without planning a change. Because sets have no order, `permissions` can no longer be indexed (`seqera_custom_role.example.permissions[0]`); use `tolist()` or a `for` expression instead. A permission listed twice is now merged into one instead of failing validation. See [#329](https://github.com/seqeralabs/terraform-provider-seqera/issues/329).

NOTES:

- **Seqera Platform API spec updated to 1.289.0.** Data links can now point at Databricks, through a new `databricks` provider and `provider_settings` with the SQL warehouse to use. Databricks is behind a Platform feature flag and `databricks` is not an accepted `provider_type` yet, so `provider_settings` is not exposed on `seqera_data_link`. Available in the SDK only: the Workload Identity binding query parameters on the data link and platform endpoints, the Intelligent Compute `additionalRegions` of the AWS platform description, and the `TABLE` data link item type. The Workload Identity credential validation response now reports `bindings` instead of `roles`.

# v0.47.0

FEATURES:

- **Multi-region Intelligent Compute on AWS.** New `additional_regions` in `intelligent_compute_config` on `seqera_aws_cloud_ce` and the `aws_cloud` block of `seqera_compute_env`: regions besides the compute environment's own where the Seqera Scheduler may run a run's tasks, each with an optional `network` (`vpc_id`, `subnet_ids`, `security_groups`). A region without a network uses its default VPC. Regions must be in the AWS partition and on the same continent as the compute environment's region. Changing it forces replacement, like the rest of `intelligent_compute_config`. `additional_regions = []` is the same as omitting it and plans no change. Values Platform would store differently, and so replace the compute environment on every apply, fail `terraform validate`: a region not in lower case or with surrounding whitespace, a `network` that names nothing, an empty `subnet_ids` or `security_groups`, and blank, padded or repeated ids. Multi-region scheduling is AWS only: setting `additional_regions` on `seqera_azure_cloud_ce`, `seqera_gcp_cloud_ce` or the `azure_cloud`, `google_cloud` and `local_platform` blocks of `seqera_compute_env` now fails `terraform validate` and `terraform plan`.

NOTES:

- **Seqera Platform API spec updated to 1.283.0.** Workspace participants can now be given member budgets when they are added, and organization members a role. Both are available in the SDK only: use `seqera_workspace_budget_member` for member budgets. Its documentation now shows how to add a person to the organization and the workspace and give them a budget in the same apply.

# v0.46.0

FEATURES:

- **New budget resources: `seqera_org_budget`, `seqera_workspace_budget`, `seqera_workspace_budget_member` and `seqera_workspace_budget_agent`.** Each sets the monthly budget of one type, `CPU_HOURS` (CPU hours of pipeline runs and Studios) or `TOKENS` (Co-Scientist tokens), of an organization, a workspace, a workspace member or a workspace agent. Arguments: `org_id`, `type`, `amount` (zero or more), `reason`, plus `workspace_id` on the workspace, member and agent budgets, `user_id` on the member budget and `agent_id` on the agent budget. Changing `amount` updates the budget in place; changing any other argument except `reason` replaces it. A budget applies per calendar month (UTC) and counts the usage of the whole month, also when it is set during it. `reason` is kept in Platform's budget change history: it is sent when the budget is set or changed, not when it is destroyed, and recorded only when `amount` changes, so change `reason` together with `amount`. It is never read back, so it causes no drift. Usage figures are not exposed. Organization and workspace budgets require the organization owner role, member and agent budgets the workspace owner or admin role; service accounts cannot manage budgets, so use a personal access token. Platform has no endpoint that returns a single budget, so the provider reads a budget from the budget list of its organization, workspace or agent; a budget removed outside Terraform is dropped from the state and planned for re-creation. Import with a slash-separated ID, for example `1234/CPU_HOURS`, `1234/5678/CPU_HOURS`, `1234/5678/42/TOKENS` or `1234/5678/<agent_id>/TOKENS`.

NOTES:

- **Seqera Platform API spec updated to 1.280.0.** The budget write endpoints are exposed through the new budget resources above; the budget changes, statement, check and user budget endpoints, and the Studio task-debug endpoints, are available in the SDK only.

# v0.45.0

BREAKING CHANGES:

- **`head_job_memory_mb` must be at least 3584 on compute environments.** The Platform now rejects a head job memory below 3584 MiB when a compute environment is created, and the attribute forces replacement, so every configured value reaches a create call. The limit is now checked at plan time on `seqera_aws_batch_ce`, `seqera_aws_compute_env`, `seqera_azure_batch_ce`, `seqera_gcp_batch_ce` and the `aws_batch`, `azure_batch`, `eks_platform`, `gke_platform`, `google_batch` and `k8s_platform` blocks of `seqera_compute_env`. A configuration that sets a lower value now fails `terraform validate` and `terraform plan`, even for an existing compute environment that is not otherwise changing; raise it to 3584 or more, or remove it to use the platform default. Leaving it unset is unaffected. The descriptions now state the real defaults, replacing an outdated "default: 1024" on AWS Batch. The `google_lifesciences` block and the launch settings of `seqera_pipeline`, `seqera_action` and `seqera_workflows` have no such limit and are unchanged.

FEATURES:

- **Studio sandbox on `seqera_agent`.** New optional `studio_sandbox` block (`session_id`, `workspace_id`) runs the agent in an existing Studio session; when it is null, runs use a scratch sandbox. New `sandbox_auto_change` (default `false`) lets the agent switch its sandbox during a run. The name of the selected Studio is exposed read-only as `studio_sandbox_name`.

- **`store_location` on `seqera_workspace_lineage_settings`; `store_name` deprecated.** New `store_location` sets the lineage store as a cloud storage path within your existing bucket, for example `s3://my-bucket/lineage`, so lineage no longer has to live at the bucket root. It replaces `store_name`, which is deprecated and now shows a warning: a `store_name = "my-bucket"` corresponds to `store_location = "s3://my-bucket"`. Checked at plan time: in `MANUAL` mode set `store_location`, or `store_name` alone for existing configurations, but not both; in `AUTO` mode set neither, as Platform chooses the store. Existing configurations that use `store_name` keep working unchanged.

- **Seqera Scheduler status on Seqera Compute.** New read-only `sched_enabled` on the `seqeracompute_platform` block of `seqera_compute_env` reports whether pipelines on the compute environment run on the Seqera Scheduler. Seqera sets it, and the Scheduler settings, when the compute environment is created; they cannot be configured from Terraform.

- **Authenticate as a service account with client credentials.** The provider can now authenticate with a service account's OAuth client credentials instead of a personal access token, for automation such as CI pipelines. Set the new `client_id` and `client_secret` provider attributes, or the `TOWER_CLIENT_ID` and `TOWER_CLIENT_SECRET` environment variables. The provider exchanges them at the Platform's token endpoint (`{server_url}/token`) for a short-lived access token and requests a new one when it expires, so long runs are not interrupted. Configure either a personal access token or client credentials, not both: the provider reports an error when both are set, when only one of `client_id` and `client_secret` is set, or when neither method is set, counting the provider block and the environment variables. Client secrets are issued by an organization owner from the service account's page in the Seqera UI, or with the new `seqera_service_account_secret` resource. The service account acts with its own permissions: it only reaches workspaces it has been added to and cannot hold an organization role above Member, so organization-level resources such as `seqera_orgs`, `seqera_teams` and workspace creation still need a personal access token. Service account client credentials must be enabled for the organization; if they are not, the token exchange fails with an `unauthorized_client` error.

  On self-hosted deployments, whose `server_url` includes the `/api` path, also set the new `token_url` attribute (or `TOWER_TOKEN_URL` environment variable) to the full token endpoint, for example `https://seqera.my-company.io/api/token`. Without it the token is requested from `https://seqera.my-company.io/token` and the exchange fails. Seqera Cloud with the default `server_url` needs no `token_url`. See [#319](https://github.com/seqeralabs/terraform-provider-seqera/issues/319).

- **New `seqera_service_account_secret` resource.** Issues a client secret for a service account, so a service account and its credentials can be managed entirely in Terraform. Arguments: `org_id`, `service_account_id` and `expiry_days` (30, 90, 180 or 365); changing any of them issues a new secret. The secret value is returned only once, so it is stored in the state as the sensitive `secret` attribute; the resource also exposes `client_id`, `hint`, `status`, `created_at` and `expires_at`. Use its `client_id` rather than `seqera_service_account.client_credentials.client_id`, which is still null in the apply that issues the first secret. Destroying the resource revokes the secret. A service account holds at most 2 live secrets: rotate with `create_before_destroy` and `replace_triggered_by` on a `time_rotating` resource. A secret that expires or is revoked outside Terraform is removed from the state, so the next plan issues a new one. Import is not supported, because the secret value cannot be retrieved after it is issued. See [#318](https://github.com/seqeralabs/terraform-provider-seqera/issues/318).

BUG FIXES:

- **`machine_types = []` no longer forces a compute environment replacement on every plan.** On the `intelligent_compute_config` block of `seqera_aws_cloud_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_cloud_ce` and the `aws_cloud`, `azure_cloud`, `google_cloud` and `local_platform` blocks of `seqera_compute_env`, an empty `machine_types` was never sent to the API, which returned the field as null, so every plan planned to destroy and recreate the compute environment. An unset value is now read as `[]`, so setting `machine_types = []` and leaving it out both plan cleanly, and the description no longer recommends `[]` over leaving it out. Existing compute environments are not replaced on upgrade: the first refresh stores `machine_types = []` in the state without planning a change, and Classic-mode compute environments are unaffected. See [#321](https://github.com/seqeralabs/terraform-provider-seqera/issues/321).

NOTES:

- **Seqera Platform API spec updated to 1.274.4.**

- **Credential and compute environment attributes documented.** Fields of `seqera_credential` that had no description (AWS, Azure, Git provider and container registry keys) now describe what they hold, and `network` and `subnetworks` on the `google_cloud` block of `seqera_compute_env` and on `seqera_gcp_cloud_ce` explain how short names resolve. Behaviour is unchanged.

- **Authentication documentation updated.** The provider documentation lists the client credentials attributes with their environment variables and shows a self-hosted configuration.

- **Intelligent Compute descriptions no longer say EC2.** `machine_types` and `provisioning_model` in `intelligent_compute_config` described EC2 instance types and an EC2 provisioning strategy on every resource, including `seqera_azure_cloud_ce`, `seqera_gcp_cloud_ce` and the `azure_cloud`, `google_cloud` and `local_platform` blocks of `seqera_compute_env`. They are now provider-neutral. Behaviour is unchanged.

- **Azure Cloud networking documented; Intelligent Compute examples for Azure and Google Cloud.** `network_id` on `seqera_azure_cloud_ce` and the `azure_cloud` block of `seqera_compute_env` now explains that it selects an existing virtual network in the compute environment's region, and that Seqera creates one when it is omitted. New examples on `seqera_azure_cloud_ce` (Intelligent Compute, existing virtual network) and `seqera_gcp_cloud_ce` (Intelligent Compute) show `machine_types` with each cloud's machine type names. Behaviour is unchanged.

# v0.44.0

BREAKING CHANGES:

- **`intelligent_compute_config.backend_strategy` removed.** The `ECS` and `EC2` Intelligent Compute backends are deprecated, and the API accepts only `VM` (its default) when creating a compute environment, so the attribute no longer has a meaningful choice. It is removed from `seqera_aws_cloud_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_cloud_ce` and the `aws_cloud`, `azure_cloud`, `google_cloud` and `local_platform` blocks of `seqera_compute_env`. The provider no longer sends it, so new compute environments use `VM`. Remove `backend_strategy` from your configurations. Existing state upgrades without a diff and existing compute environments are not replaced, including ones created with `ECS` or `EC2`, which keep their backend. The `backend_strategy` plan-time validator is removed along with the attribute.

FEATURES:

- **Nextflow Global Cache on compute environments.** New `config.global_cache_enabled` and `config.global_cache_path` on `seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_aws_compute_env`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce` and the `aws_batch`, `aws_cloud`, `azure_batch`, `azure_cloud`, `google_batch`, `google_cloud` and `seqeracompute_platform` blocks of `seqera_compute_env`. `global_cache_path` is the object storage folder Nextflow uses as its Global Cache. The settings are checked at plan time with the rules the Platform applies: `global_cache_enabled = true` and `global_cache_path` must be set together, and the path must use the storage scheme of the compute environment's platform (`s3://`, `gs://` or `az://`), name a bucket, and be in canonical form (no repeated or trailing slashes), which also avoids an inconsistent result after apply. Changing either forces replacement.

- **Spot VMs on Azure Batch Forge pools.** New `low_priority` on `config.forge.head_pool` and `config.forge.worker_pool` of `seqera_azure_batch_ce` and the `azure_batch` block of `seqera_compute_env`. When true, the pool runs on Spot (low-priority) VMs, which Azure can evict at any time; Azure Batch requeues the tasks of evicted nodes. The Platform allows it only on the worker pool in dual-pool mode, so the head job always runs on dedicated VMs. Changing it forces replacement.

- **Bucket access on Seqera Compute.** New `allow_buckets` on the `seqeracompute_platform` block of `seqera_compute_env`: S3 buckets in your own AWS account (`s3://bucket[/path]`) the compute environment can read and write. It cannot be changed after creation, so changing it forces replacement. The bucket policy that grants the compute environment's roles access to each bucket is exposed read-only as `compute_env.bucket_policies`, keyed by bucket, once the compute environment resources are created.

- **Client credentials status on `seqera_service_account`.** New read-only `client_credentials` block with the OAuth `client_id`, the `status` of the client credentials and `expires_at`. It is null when service account client credentials are not enabled for the organization.

NOTES:

- **Seqera Platform API spec updated to 1.257.0.**

- **AWS Cloud subnet failover documented.** The `subnet_ids` description on `seqera_aws_cloud_ce` and the `aws_cloud` block of `seqera_compute_env` said only the first subnet was used outside Intelligent Compute. The Nextflow head instance now tries the subnets in order and moves to the next one when a subnet or its Availability Zone has no capacity, so list subnets in different zones. All subnets must be in one VPC. The provider already sent the whole list, so behaviour is unchanged.

- **Documentation filled in for Studio privacy and Azure credentials.** `is_private` and `allowed_users` on `seqera_studios`, and `batch_name` and `storage_name` on the Azure keys of `seqera_credential`, now describe what they do.

# v0.43.0

BREAKING CHANGES:

- **`sched_enabled` renamed to `intelligent_compute_enabled` on Azure and Google Cloud compute environments.** Applies to `seqera_azure_cloud_ce`, `seqera_gcp_cloud_ce` and the `azure_cloud` / `google_cloud` blocks of `seqera_compute_env`, matching `seqera_aws_cloud_ce` and the name of the companion `intelligent_compute_config` block. Configurations that set `sched_enabled` must switch to the new name. The value sent to the API is unchanged.

  Existing state migrates automatically: `seqera_azure_cloud_ce` and `seqera_gcp_cloud_ce` move to schema version 2 and `seqera_compute_env` to schema version 3, and their state upgraders carry the value across, so there is no diff and no replacement.

  As on AWS Cloud, setting `intelligent_compute_config` while `intelligent_compute_enabled` is false or unset is now rejected at plan time on these resources.

- **`configuration.cpu` and `configuration.memory` on `seqera_studios` no longer default to 2 and 8192.** They are now optional and computed, and the Platform chooses the value when they are unset: the Git repository's Studio configuration if `remote_config` is set, otherwise the compute environment's default (`0`). A provider-side default would otherwise override what the repository asks for. A new Studio that relied on the implicit values now gets the compute environment default, so set them explicitly to keep the previous sizing. Existing Studios are not replaced, because changing an unset attribute never forces replacement. `gpu` still defaults to 0.

FEATURES:

- **Pipeline-status triggers and agent outcomes on `seqera_action`.** A new `pipeline_status` source, configured through a `pipeline_status` block, fires the action when a watched pipeline's run reaches a given state (`run_status`). A new `response_type` chooses what the action does when it fires: `pipeline` (the default) launches a run, and `agent` runs the workspace agent named in the new `agent` block. `agent` is only allowed for `bucket`, `cron` and `pipeline_status` sources. `launch` is no longer required: a `pipeline` action still needs it, while an `agent` action must set `agent` and must not set `launch` or `pipeline`, all checked at plan time. Changing `response_type` or `agent.agent_config_id` forces replacement. A new optional `pipeline` block links a `pipeline` action to an existing Launchpad pipeline and version, so each run is recorded against it. A new `label_ids` attaches labels to actions that have no launch. The most recent firing is exposed read-only as `last_trigger`, and the pipeline-status trigger as `config.pipeline_status`.

- **New `seqera_pipeline_action` and `seqera_agent_action` resources.** One resource per action outcome, alongside the generic `seqera_action`, which keeps supporting both. Their schemas state the rules that `seqera_action` checks at plan time:
  - `seqera_pipeline_action` launches a run: `launch` is required, `pipeline` optionally links a Launchpad pipeline, and `source` defaults to `tower`. Labels go in `launch.label_ids`.
  - `seqera_agent_action` runs a workspace agent: `agent_id` (the `seqera_agent` to run) is a top-level required argument, `source` is required and limited to `bucket`, `cron` and `pipeline_status`, and there is no `launch` or `pipeline`. Labels go in `label_ids`.

  Neither has `response_type`. Each takes the `bucket`, `cron` or `pipeline_status` block that matches `source` (`tower` and `github` take none), and setting any other trigger block is rejected at plan time. Unlike `seqera_action`, both read the trigger blocks back from the Platform, so changes made outside Terraform show up in the plan. Importing an action of the other outcome is refused with an error naming the right resource.

  An existing `seqera_action` can move to the matching resource without being recreated, using a `moved` block (Terraform 1.8+). For an agent action, replace `agent = { agent_config_id = ... }` with `agent_id`; in both cases drop `response_type`. A move to the wrong outcome is refused.

- **New `seqera_service_account` resource and data source.** Manage organization service accounts (`org_id`, `name`, `description`), the non-human identities agents run as. `id` feeds `seqera_agent.service_account_id` and `member_id` feeds `seqera_workspace_participant.member_id`; the participant's role must allow launching agents (`launch` or higher, not `connect` or `view`). The data source looks an existing account up by `org_id` and `name`. Service account names are unique across the whole platform. Deleting a service account removes it from every workspace; the platform then disables the agents bound to it and pauses the actions that target them, which a plan does not show. Requires service accounts to be enabled on the Platform instance.

- **New `seqera_agent` resource and data source.** Manage workspace agents (`workspace_id`, `name`, `agent_instructions`, `description`), which actions and direct launches run. `service_account_id` is required and sets the identity the agent runs as: the Platform rejects agents without a service account, and the account must already be a workspace participant with a role that allows launching agents. `github_app_credential_id` binds a GitHub App credential. `status` is read-only and can change outside Terraform; enabling and disabling agents is not managed by the provider. The data source looks an agent up by `workspace_id` and exact `name`. Requires service accounts to be enabled on the Platform instance.

- **Fusion metrics collection on compute environments.** New top-level `fusion_metrics_collection_enabled` on `seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce` and `seqera_aws_compute_env`. It updates in place — changing it does not replace the compute environment. On the Batch/Forge environments it requires `enable_fusion = true`, enforced at plan time rather than failing at apply. Not exposed on `seqera_slurm_ce` (no Fusion support in its config) or `seqera_managed_compute_ce` (backend-owned config).

- **New `seqera_aws_credentials_federation_setup` and `seqera_gcp_credentials_federation_setup` data sources.** Surface `GET /credentials/federation-setup` — the values an administrator copies into their cloud provider console before a workload-identity credential can be created. Each data source flattens the API's untyped `[{label, value}]` list into typed attributes for its provider, and keeps the raw `setup_values` list alongside so nothing the API returns is unreachable. Only AWS and GCP are surfaced; the endpoint returns an empty list for every other provider.

- **`workloadIdentity` mode on `seqera_aws_credential`.** The `mode` enum now accepts `workloadIdentity` — OIDC workload identity federation against `assume_role_arn`, with no stored long-lived key. The fields each mode allows are now checked at plan time: `keys`, or no mode, requires `access_key` and `secret_key`; `role` and `workloadIdentity` require `assume_role_arn` and reject `access_key` and `secret_key`; and `workloadIdentity` also rejects `use_external_id = true`. These are the rules the Platform enforces at apply, so the configurations they reject already failed there. Platform installations that allow instance credentials (`TOWER_ALLOW_INSTANCE_CREDENTIALS=true`) do not enforce them — there, a role ARN without keys is assumed with the instance's own identity — so the provider reads that setting from `/service-info` and skips the checks on those installations. The `resource_keys_role_external_id.tf` example set `mode = "role"` together with static keys; it now leaves `mode` unset, as keys credentials default to `keys`. The Platform does not allow changing the mode of an existing credential, so changing `mode` now forces replacement instead of an update that fails at apply; compute environments that reference the credential are updated to the new `credentials_id` in the same plan. `workloadIdentity` is gated behind the Identity Federation feature flag, which is not detectable at plan time, so it can still fail at apply. See the new [AWS Credentials with Workload Identity Federation](docs/guides/aws-workload-identity-federation.md) guide and the `resource_workload_identity.tf` example.

- **Customer-managed KMS key for pipeline-secret encryption on AWS.** New `config.secrets_kms_key_id` on `seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_aws_compute_env` and the matching `seqera_compute_env` blocks. Accepts a key ARN or key id, and encrypts the temporary Secrets Manager secrets created for runs that use pipeline secrets. When omitted, the AWS-managed default Secrets Manager key is used.

- **VPC support on Google Cloud compute environments.** New `config.network`, `config.network_tags`, `config.subnetworks` and `config.use_private_address` on `seqera_gcp_cloud_ce` and the `google_cloud` block of `seqera_compute_env`. `use_private_address = true` launches instances without an external IP and requires `network` to be set (enforced at plan time), plus Cloud NAT and Private Google Access on the subnetwork.

- **Intelligent Compute: per-user vCPU cap and Spot retry budget.** New `max_cpus_per_user` (null means unlimited) and `max_spot_attempts` on `intelligent_compute_config` across the cloud compute environments. `max_spot_attempts` counts the first attempt, must be between 1 and 10, and is only honoured for Spot provisioning — setting it alongside an explicit `provisioning_model = "ondemand"` is rejected at plan time. `prediction_model` gains `qr/v3` as a suggested value.

- **Head-node OS disk size on Azure Cloud.** New `config.boot_disk_size_gb` on `seqera_azure_cloud_ce` and the `azure_cloud` block of `seqera_compute_env`, between 50 and 4095 GB. When omitted, Azure uses the default disk size for the VM image.

- **Fusion version and snapshots on launches.** New `fusion_version`, `override_nextflow_fusion_version` and `fusion_snapshots` on the `seqera_pipeline` and `seqera_action` launch config and on `seqera_workflows`. `fusion_version` pins the Fusion release used for the run: the version must exist in the platform's system catalog and be compatible with the deployed services, and it applies only when the compute environment enables Wave and Fusion v2 and `override_nextflow_fusion_version` is true. `fusion_snapshots` can only be enabled when the compute environment runs Wave, Fusion v2 and Spot instances. When a field is null, the run inherits the source pipeline or run, then the compute environment setting.

- **Fusion version override on compute environments.** New `fusion_version` and `override_nextflow_fusion_version` in `config` on `seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_aws_compute_env`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce` and the matching `seqera_compute_env` blocks. With `override_nextflow_fusion_version = true`, launches on the compute environment use `fusion_version` instead of the Fusion version provided by the Nextflow launcher container; when it is false or unset, the container default is used. The backend ignores `fusion_version` unless the override is on, so setting it without `override_nextflow_fusion_version = true` is rejected at plan time. Changing either forces replacement, as with the other compute environment settings. `fusion_snapshots` on `seqera_gcp_batch_ce` is now checked at plan time too: it requires `enable_fusion = true`.

- **`github_app_credential_name` on `seqera_agent`.** New read-only attribute holding the name of the bound GitHub App credential.

- **Instance counts and provisioning model on `seqera_workflows`.** New read-only `instances_on_demand`, `instances_spot`, `instances_unknown` and `provisioning_model` expose the instance mix and provisioning model the Platform reports for a run.

- **`creation_source` filter on the `seqera_data_links` data source** — `user` for manually created data links, `cloud` for those discovered from credentials.

- **Billed-cost retrieval from a Cloud Billing export on Google Cloud.** New `billing_export_table` on `intelligent_compute_config` for `seqera_gcp_cloud_ce` and the `google_cloud` block of `seqera_compute_env`. It names the BigQuery table holding the Cloud Billing export, as `project.dataset.table`, and lets the platform retrieve billed cost for runs on the compute environment. The export is not retroactive, so cost is unavailable for runs that predate it. Changing it forces replacement. The field also appears on the AWS Cloud and Azure Cloud compute environments because upstream shares the schema, but those platforms ignore it, so setting it on `seqera_aws_cloud_ce`, `seqera_azure_cloud_ce` or the `aws_cloud` / `azure_cloud` blocks of `seqera_compute_env` is rejected at plan time.

- **Custom icons on `seqera_studios`.** New `custom_icon_id` sets the Studio's icon from an avatar id (from `POST /avatars`). When null the icon is inherited from the parent checkpoint, an empty string clears it explicitly, and any other value assigns that avatar. Changing it updates the Studio in place (see below). The resolved icon URL is exposed read-only as `custom_icon`, and is null when no icon is set.

- **Launch warnings on `seqera_workflows`.** New read-only `warnings` holds the warnings the platform returns when it accepts a launch.

- **Pool nodes without public IPs on Azure Batch.** New `config.use_private_address` on `seqera_azure_batch_ce` and the `azure_batch` block of `seqera_compute_env`. It creates Batch Forge pool nodes without public IP addresses, using simplified node communication. It requires Batch Forge and a `subnet_id` with outbound connectivity, such as a NAT gateway. Setting it without `subnet_id` is rejected at plan time, even when it is `false`, because the Platform rejects the field without a subnet. When omitted, the Platform enables it for Batch Forge compute environments that have a subnet. Changing it forces replacement.

- **Key Vault for pipeline secrets on Azure Cloud.** New `config.key_vault_url` on `seqera_azure_cloud_ce` and the `azure_cloud` block of `seqera_compute_env` sets the Azure Key Vault that stores pipeline secrets. When omitted, the installation default is used. The URL must be in the form `https://<vault-name>.vault.azure.net`, with a vault name of 3–24 letters, digits and non-consecutive hyphens that starts with a letter and ends with a letter or digit. This is checked at plan time. Changing it forces replacement.

- **Bucket versioning status on `seqera_data_link`.** New read-only `versioning` reports whether versioning is `ENABLED`, `SUSPENDED` or `DISABLED` on the underlying bucket. Versioning is managed on the bucket in the cloud provider, not through Seqera, so it can't be set from Terraform. It is null when the cloud provider does not report it. Every read of a data link now asks the Platform for this status, which costs one extra call from the Platform to the cloud provider per data link on each refresh.

- **`slug` on `seqera_github_app_credential`.** New read-only `slug` holds the GitHub App URL slug reported by the Platform. Only apps created through the Platform's GitHub App manifest flow have one; for apps registered by ID and private key it is null. The credential is read back after create so `slug` is known after apply, and it is sent back on update because the Platform replaces all keys when a credential is updated. The resource documentation now covers how installation tokens are issued, the use of the app's first installation only, the rule that a workspace cannot hold both a GitHub App and a GitHub personal access token credential for the same `base_url`, the `TOWER_GITHUB_APP_CREDENTIALS_ALLOWED_WORKSPACES` setting on Seqera Enterprise, and a new GitHub Enterprise Server example. `client_secret` and `webhook_secret` are not exposed: the Platform stores them only from the manifest flow and never reads them.

- **Studios built from a Git repository on `seqera_studios`.** New `remote_config` block (`repository`, `revision`, `commit_id`) creates a Studio from a Git repository: the Platform reads `.seqera/studio-config.yaml` at the given revision and builds the image with Wave on first start. Exactly one of `data_studio_tool_url` or `remote_config` is required, checked at plan time, and values set on the Studio take precedence over the repository configuration. `revision` accepts a branch, a tag or a full commit SHA and defaults to the repository's default branch. The Platform resolves it once, when the Studio is created, and records the commit, so a later commit to the branch does not change an existing Studio's configuration; to pin a Studio explicitly, set `revision` to a full commit SHA. `commit_id` is read-only and reports the resolved commit, because the Platform ignores a commit sent on create. Changing `remote_config` forces replacement. `base_image`, `custom_image` and `wave_build_url` are new read-only attributes showing what the Studio runs and what Wave built. ([#241](https://github.com/seqeralabs/terraform-provider-seqera/issues/241))

- **`seqera_studios` updates in place.** Name, description, `label_ids`, `custom_icon_id`, `compute_env_id` (to a compatible compute environment) and `configuration.cpu`, `memory`, `gpu`, `lifespan_hours` and `ssh_enabled` are changed with an update instead of replacing the Studio, which keeps its checkpoints and session ID. The Platform only updates a Studio that is stopped, errored or build-failed, the same condition as deleting one, so an update fails exactly where a replacement would. Everything else still forces replacement: `data_studio_tool_url`, `remote_config`, `spot`, `is_private`, `allowed_user_ids`, `initial_checkpoint_id`, `workspace_id`, `configuration.conda_environment` (the Platform rejects changing it on update), and `configuration.environment` and the mounted data links, which replace the Studio because the Platform reads an omitted or empty list as "unchanged", so clearing them in place would silently do nothing. For the same reason, removing every label from `label_ids` has no effect on an existing Studio; recreate it to do that.

- **New `seqera_workspace_studios_settings` resource.** Manage the Studios settings of a workspace (`org_id`, `workspace_id`, `lifespan_hours`, `private_studio_by_default`, `container_repository`, `name_strategy`). `lifespan_hours` is between 0 (unlimited) and 120, the Platform's limit, and `container_repository` must be a registry path without an `http://` or `https://` prefix; both are checked at plan time. When `lifespan_hours` is not `0`, the Platform only accepts Studios in the workspace whose `configuration.lifespan_hours` equals it. The Platform has no way to delete these settings, so destroying the resource only removes it from state and leaves the workspace's current settings in place.

- **New `seqera_workspace_lineage_settings` resource.** Manage the Data Lineage settings of a workspace (`org_id`, `workspace_id`, `credentials_id`, `region`, `lineage_default`) in both provisioning modes. With `provisioning_mode = "AUTO"` (the default) the Platform creates the bucket, SNS topic and subscription, and the apply waits until provisioning finishes, failing with the Platform's message if it ends in error. With `provisioning_mode = "MANUAL"` you pre-create the bucket and SNS topic and set `store_name` and `topic_arn`, then subscribe the Platform webhook to the topic using the read-only, sensitive `webhook_url`; `event_delivery` stays `PENDING_CONFIRMATION` until AWS confirms the subscription. `store_name` and `topic_arn` are required in `MANUAL` and rejected in `AUTO`, checked at plan time. Once AUTO provisioning has completed, `credentials_id` and `region` can't change unless you switch to `MANUAL`. `lineage_default` defaults to `false`. Destroying the resource disables lineage for the workspace and leaves the AWS infrastructure in place. Import uses a JSON object id, `{"org_id": 0, "workspace_id": 0}`. The deprecated `queue_arn` is not exposed.

BUG FIXES:

- **`seqera_workspace_participant` now creates participants with the configured role.** Previously the role was not sent when it was `view`, the resource's default, so new participants got the API's create default of `launch` while Terraform recorded `view`. The role is now sent on create, falling back to a separate role update on Platform releases that don't accept it on create.

  No state migration is required. Participants created with the default role by earlier versions may hold `launch` in the platform. They show a role change to `view` on the next plan, and applying it narrows them to read-only access as configured.

- **`seqera_google_credential` accepts every service account email the Platform accepts.** `service_account_email` now uses the Platform's pattern, `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.iam\.gserviceaccount\.com$`. The previous pattern rejected service accounts of domain-scoped projects, whose email has dots in the project part, and accepted local parts with characters such as spaces that the Platform rejects.

- **GitHub App credentials can be created with `seqera_credential`.** The `keys.github_app` block was generated from the API, but `github_app` was not an accepted `provider_type`, so no configuration could use it. `provider_type = "github_app"` is now accepted and checked against `keys.github_app` at plan time. `private_key`, `client_secret` and `webhook_secret` are now marked sensitive and are no longer shown in plan output. `slug` is now read-only and keeps its value across updates. This is the way to manage GitHub App credentials in a personal (user) context; workspace configurations should prefer `seqera_github_app_credential`, which is now listed among the typed credential resources in the `seqera_credential` documentation and in the migration guide.

- **Compute environment create and delete no longer time out after 5 minutes.** The provider polls a compute environment until it reaches `AVAILABLE` on create, or is gone on delete. That wait is now capped at 15 minutes instead of 5, so deletions that take longer no longer fail with `timeout waiting for compute environment (last status: DELETING)`. Applies to every compute environment resource. ([#283](https://github.com/seqeralabs/terraform-provider-seqera/issues/283))

- **Rejected compute environment deletions now fail `terraform destroy` instead of being treated as success.** The compute environment resources (`seqera_aws_batch_ce`, `seqera_aws_cloud_ce`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce`, `seqera_slurm_ce`, `seqera_managed_compute_ce`) accepted an HTTP 400 from the Platform as a completed delete, so a refused deletion, for example of an environment with active jobs, reported `Destruction complete` and dropped the resource from state while the compute environment stayed in the Platform. A 400, or the 409 the Platform returns for a conflicting deletion, now fails the destroy with the Platform's message and keeps the resource in state, so the destroy can be retried. A 404 still counts as already deleted. The same applies to `seqera_compute_env` and `seqera_aws_compute_env`, which already failed on these responses but now also show the Platform's message.

  Environments that were dropped from state by an earlier destroy are still present in the Platform and have to be removed there or re-imported.

- **`seqera_action` can be imported again for workspace actions.** `workspace_id` was optional on the action operations, so the generated import took a bare action ID and read the action without a workspace, which the API rejects with 403 for workspace actions; the import failed with "Cannot import non-existent remote object". `workspace_id` is now required and the import ID is the composite `{"action_id": "...", "workspace_id": 0}`. Personal-workspace actions are not supported by the provider.

- **`seqera_studios` can be imported for workspace Studios.** `workspace_id` was optional on the Studio operations, so the generated import took a bare ID and read the Studio without a workspace, and the import failed with "Cannot import non-existent remote object". Importing with a JSON ID also crashed the provider. `workspace_id` is now required on the Studio operations and the import ID is the composite `{"id": "...", "workspace_id": 0}`. The old bare-ID form is no longer accepted; it never worked for workspace Studios. `compute_env_id` is now read back, and `auto_start`, which only applies on create and is never returned by the API, no longer forces replacement, so an imported Studio does not plan a replacement because of either.

NOTES:

- **`dataset_id` and `filter` dropped from the `bucket` block of `seqera_action`.** The API no longer accepts them on bucket triggers, so they are gone from both the `bucket` argument block and the read-only `config.bucket`. Configurations that set either attribute must remove it. The bucket action type was never enabled in production, so no real state should hold them. No state migration is required.

- **Dead `label` and `value` attributes dropped from `seqera_credential`.** Platform 1.214.0 added a read-only `setupValues` array to the describe-credentials response, which flattened into two bare computed attributes at the resource root. They were never populated, so they always read null. No state migration is required. The same values are reachable through the two federation-setup data sources above.

- **Fusion examples corrected on the Cloud compute environments.** The `seqera_aws_cloud_ce` and `seqera_gcp_cloud_ce` examples set `enable_wave` and `enable_fusion`, which are not attributes of those resources — Fusion v2 and Wave are always on for Cloud compute environments and are not user-settable. The examples now omit them.

- **GCP Workload Identity Federation guide rewritten to match the Platform.** It described a single `:workflow` subject and told readers to bind exact subjects, but one credential presents four subjects (`platform`, `data`, `studio`, `workflow`) and credential validation uses `platform`, so a configuration built from the guide failed validation. The guide now binds the whole pool, pinned to the workspace with the recommended attribute condition, sets the audit `google.subject` mapping, adds the `roles/iam.serviceAccountTokenCreator` self-binding needed for presigned downloads, and takes the issuer, mapping and condition from `seqera_gcp_credentials_federation_setup`. The `token_audience` description now matches the Platform: set it only when the provider has a custom allowed audience.

- **Provider index example corrected.** The quick-start `seqera_aws_credential` set `assume_role_arn` inside a `keys` block, which is not an attribute of the resource, so the example did not parse. It now sets `assume_role_arn` directly, with `use_external_id = true` so it also works on Seqera Cloud.

- **At most one container registry on Azure Batch Forge pools.** `config.forge.container_reg_ids` on `seqera_azure_batch_ce` and the `azure_batch` block of `seqera_compute_env` now accepts a single credential ID, matching the Platform's limit. A longer list is rejected at plan time instead of failing at apply.

# v0.42.0

FEATURES:

- **Allow-list support on `seqera_studios` (Seqera Enterprise 26.2+ / Cloud).** New `allowed_user_ids` names the users, besides the creator, permitted to connect to and start a **private** Studio. Only valid when `is_private = true` (enforced at plan time), currently capped at one additional user, and the creator is always allowed (dropped from the list if included). Changing the list forces replacement. The resolved membership is exposed read-only via the new `allowed_users` attribute (`id`, `user_name`, `email`, `avatar`).

- **Nextflow version selection on launches (Seqera Enterprise 26.2+ / Cloud).** New `nextflow_version` on `seqera_pipeline`, `seqera_action`, and `seqera_workflows` launch config pins the Nextflow release used for the run. The version must exist in the platform's system catalog and satisfy the minimum configured for the compute environment's type.

# v0.41.0

FEATURES:

- **EBS boot-disk encryption on `seqera_aws_cloud_ce`.** Two new fields on the AWS Cloud compute environment: `ebs_encrypted` encrypts the boot EBS volume of provisioned instances (defaults to `false`), and `ebs_kms_key_id` supplies a KMS key ARN for that encryption. When `ebs_kms_key_id` is omitted, the account/region default EBS encryption key is used. Setting `ebs_kms_key_id` without `ebs_encrypted = true` is rejected at plan time.

- **VPC and multi-subnet placement on `seqera_aws_cloud_ce`.** New `vpc_id` scopes subnet and security-group selection, and `subnet_ids` (a list) replaces the single-value `subnet_id` — the first subnet is used for basic placement while Intelligent Compute may use all of them. `subnet_id` is now **deprecated** in favour of `subnet_ids`, and the two are mutually exclusive (setting both errors at plan time).

- **Intelligent Compute (`sched_config`) configuration across cloud compute environments.** `seqera_aws_cloud_ce`, `seqera_azure_cloud_ce`, `seqera_gcp_cloud_ce` (and the generic `seqera_compute_env`) now expose the Intelligent Compute scheduler config, including:

  - `backend_strategy` — `ECS` (AWS, default), `EC2` (AWS), or `VM` (provider-agnostic).
  - `prediction_model` — resource-prediction model used to size tasks (`none`, `qr/v1`, `qr/v2`).
  - `fusion_snapshots` — resume interrupted (e.g. spot-reclaimed) tasks from a snapshot instead of restarting.
  - `nvme_enabled` — restrict to instance types with local SSD (NVMe) storage.
  - `pool` — warm-pool configuration (`enabled`, `desired_warm`, `scale_to_zero_secs`) to keep idle VMs ready for sub-5s task start latency.

- **Per-run output directory on launches.** New `output_dir` on `seqera_pipeline`, `seqera_action`, and `seqera_workflows` launch config, passed as Nextflow `-output-dir` (requires Nextflow 24.10.0+ and workflow outputs syntax).

DEPRECATIONS:

- **`subnet_id` on `seqera_aws_cloud_ce` is deprecated** in favour of `subnet_ids`. Use `subnet_ids` for new compute environments. Existing compute environments configured with `subnet_id` continue to work — the field remains supported by the API and does not need to be changed. Do not swap `subnet_id` for `subnet_ids` on an existing CE: both fields force replacement, so the change would recreate the compute environment. The two fields are mutually exclusive.

# v0.40.3

FEATURES:

- **New typed `seqera_slurm_ce` compute environment resource** for managing Slurm HPC clusters, continuing the split of platform-specific compute environments out of the generic `seqera_compute_env`. Seqera connects to the cluster's login/head node over SSH (via a `seqera_ssh_credential`) and submits the Nextflow head job to Slurm. Config fields (`work_dir`, `host_name`, `user_name`, `launch_dir`, `head_job_options`, queues, `pre_run_script`, etc.) are set at the resource root — there is no nested `config` block.

NOTES:

- **Import existing Slurm compute environments with `seqera_slurm_ce`, not the generic `seqera_compute_env`.** Importing a compute environment into the generic resource panics, because its polymorphic `compute_env` block is null when Terraform first reads state ([#226](https://github.com/seqeralabs/terraform-provider-seqera/issues/226)). The typed resources have a flat schema that imports cleanly; the `seqera_compute_env` docs now direct users to them.

# v0.40.2

BREAKING CHANGES:

- **`resume` removed** from `seqera_workflows`, `seqera_pipeline.launch`, and `seqera_action.launch`. As it was non-functional.

- **Read-only `workflow` run-report block removed** from `seqera_workflows`.

- **Read-only `launch.compute_env` object removed** from `seqera_pipeline` and `seqera_action`. It duplicated CE config already managed by the compute-env resources. `launch.compute_env_id` is unchanged.

No state migration is required — Terraform drops the old attributes on the next write.

BUGFIXES:

- **Removing a launch field from config now applies the removal** instead of silently planning "no changes". Previously, deleting an attribute such as `params_text` from a `seqera_pipeline` or `seqera_action` launch block left the old value server-side. Now:

  - `params_text`, `revision`, `config_text`, `tower_config`, `pre_run_script`, `post_run_script`, `main_script`, `entry_name`, `schema_name`, `run_name`, `head_job_cpus`, `head_job_memory_mb`, `pipeline_schema_id`, and `work_dir` clear on removal.
  - `pull_latest` and `stub_run` default to `false`; `config_profiles`, `user_secrets`, and `workspace_secrets` default to `[]`.

  The same defaults apply to the corresponding top-level fields on `seqera_workflows`.

ENHANCEMENTS:

- **Quieter plans.** Server-managed echo fields (`pipeline_id`, creator attribution, `launch_container`, `optimization_*`, `session_id`, etc.) no longer flip to "(known after apply)" on every in-place update, and a `seqera_workflows` replacement diff now shows the triggering line plus `workflow_id` instead of ~120 lines of resolved config.

UPGRADE NOTES:

- The first plan after upgrading shows a one-time in-place update on existing `seqera_workflows` resources, materialising the new defaults (`user_secrets`/`workspace_secrets` `null -> []`, `pull_latest`/`stub_run` `null -> false`). Applying it is a state-only write — no API calls, no runs launched or modified.

# v0.40.1

FEATURES:

- **New `seqera_github_app_credential` resource** for authenticating against a pre-existing GitHub App, as an alternative to a personal access token (`seqera_github_credential`).

# v0.40.0

FEATURES:

- **New typed compute environment resources.** Splits the platform-specific compute environments out of the catch-all `seqera_compute_env` into first-class resources with mode-specific schemas and validators: `seqera_gcp_batch_ce`, `seqera_gcp_cloud_ce`, `seqera_azure_batch_ce`, `seqera_azure_cloud_ce`, `seqera_aws_cloud_ce`. Existing `seqera_compute_env` deployments can migrate without re-creating the resource via a `moved {}` block:

  ```terraform
  moved {
    from = seqera_compute_env.example
    to   = seqera_gcp_batch_ce.example
  }
  ```

  Migrations are only supported from the generic `seqera_compute_env` (no cross-cloud or cross-platform moves).

- **Fine-grained access control (Cloud Pro / Enterprise v25.3+).** New `seqera_custom_role` resource + data source for org-scoped custom roles, plus `seqera_team` and `seqera_permissions` data sources. `seqera_workspace_participant` drops its role enum so custom roles are accepted alongside the predefined ones. See [docs/guides/fine-grained-access-control.md](docs/guides/fine-grained-access-control.md).

- **Pipeline version promotion and pinning.** New `seqera_pipeline_version` resource (rename in place, pin the platform default against out-of-band UI changes) and `seqera_pipeline_versions` data source. The resource does not create or delete versions — drafts appear automatically when a versionable field on `seqera_pipeline` changes. See [docs/guides/pipeline-versioning.md](docs/guides/pipeline-versioning.md).

- **New `seqera_pipeline_schema` resource for custom pipeline parameter schemas** — populates the Launchpad's custom parameters form. Server-side rows are immutable: content updates force replace, and `terraform destroy` is a no-op (no DELETE endpoint). See [docs/guides/pipeline-schema-custom-upload.md](docs/guides/pipeline-schema-custom-upload.md).

- **New typed Azure credential resources.** Splits the three Azure authentication modes previously conflated under `seqera_credential` into first-class resources: `seqera_azure_credential` (Batch shared key), `seqera_azure_entra_credential` (Batch with Entra service principal), and `seqera_azure_cloud_credential` (Cloud SingleVM with Entra service principal). The generic `seqera_credential` also accepts `provider_type = "azure-cloud"` and no longer crashes with "unknown after apply" when `keys.azure_cloud` is used. See [docs/guides/migrating-from-seqera-credential.md](docs/guides/migrating-from-seqera-credential.md).

- **AWS IAM role-based authentication on `seqera_aws_credential`**, with cross-account external ID support, alongside the existing access-key flow.

- **Google Workload Identity Federation on `seqera_google_credential`** — authenticate to GCP without storing a long-lived service account key. Recommended path for new deployments. See [GCP Credentials with Workload Identity Federation](docs/guides/gcp-workload-identity-federation.md).

- **Microsoft Entra ID (service principal) authentication on `seqera_azure_credential`**, alongside the existing shared-key flow.

ENHANCEMENTS:

- **Automatic retry on transient API failures.** All provider API calls now retry on connection errors, timeouts, HTTP 429, and HTTP 502/503/504, with exponential backoff (500ms → 30s, 5-minute cap). 4xx (other than 429) and HTTP 500 are not retried. Addresses prior `failure to invoke API` / `read: connection timed out` failures on `seqera_data_link`, `seqera_pipeline`, and `seqera_credential`.

- **Plan-time warning when pre/post-run scripts exceed 1024 bytes.** Seqera Cloud rejects scripts above this limit; Enterprise installs can raise it via platform config, so a warning (not an error) now fires at plan time on `pre_run_script` / `post_run_script` for compute environments, `seqera_pipeline.launch`, and `seqera_workflows`. Apply still proceeds.

- **Compute environment fields documented and named consistently across clouds.** Field descriptions, "requires replacement" annotations, and the `enable_fusion` / `enable_wave` naming (formerly `fusion2_enabled` / `wave_enabled`) now match across Google Cloud, Azure Cloud, AWS Cloud, and Google Cloud Batch.

- **SSH access on Studios** is now exposed in state, and `mount_data` has been restructured for stronger typing (the old string-list form is deprecated).

- **Plan-time validation of compute environment feature dependencies**, matching the Seqera Platform UI:

  - Fusion v2 requires Wave containers
  - Fast instance storage and Fusion Snapshots require Fusion v2
  - Fargate for head jobs requires Fusion v2 and Spot provisioning, and is not compatible with EFS or FSx
  - Graviton (ARM64) requires Fargate, Wave, and Fusion v2
  - Additional field-level validations for EBS, EFS, and DRAGEN dependencies
  - On AWS compute environments, `work_dir` must be a `s3://` URI with no trailing slash, and `sched_config` must be paired correctly with `sched_enabled` — both surfaced at plan time rather than as 4xx errors during apply

- **`.id` alias added to 20+ resources** for consistency with the Terraform convention `seqera_<resource>.<name>.id`. Both the new `.id` and the existing `{entity}_id` attribute hold the same value; existing HCL is unaffected. `seqera_custom_role` and `seqera_primary_compute_env` are intentionally excluded — their identities are composite or action-like.

DEPRECATIONS:

- **Azure Batch `delete_jobs_on_completion` is deprecated.** Replaced by three boolean fields: `delete_jobs_on_completion_enabled`, `delete_pools_on_completion`, `delete_tasks_on_completion`. The old string field still works (with a plan-time warning) for compatibility with Platform v25.1 and earlier; v26.1+ users should migrate (e.g. `delete_jobs_on_completion = "on_success"` → `delete_jobs_on_completion_enabled = true`). State is upgraded automatically when upgrading `seqera_compute_env` from v0.30.x; updating your config will not force a resource replacement.

- **`seqera_aws_compute_env`** is deprecated in favour of `seqera_aws_batch_ce`. Same schema and API; migrate via a `moved {}` block (see the resource docs). `terraform plan` surfaces a deprecation warning.

- **`ebs_auto_scale` and `ebs_block_size`** in AWS Batch Forge are deprecated — not compatible with Fusion v2. Use `ebs_boot_size` for the root volume.

BUGFIXES:

- **`seqera_action` updates no longer fail with HTTP 400 "Launch ID value can't change".** Originally reported on 0.30.4 as "actions don't update when secrets are involved" — in reality every `launch` mutation (compute env, params, secrets, revision) failed because the SDK stopped echoing back `launch.id` on PUT. The fix restores the round-trip; previously the only workaround was `terraform taint`.

- **Compute environments deleted in the UI no longer break `terraform plan`.** Previously, refreshing a CE that had been deleted outside Terraform failed with an unmarshal error; now `terraform plan` cleanly proposes to recreate it, and `terraform destroy` on an already-removed CE is a silent no-op. Affects every typed CE resource.

- **List fields now accept values from data sources.** `terraform plan` no longer fails with `Received unknown value, however the target type cannot handle unknown values` when feeding list-of-string fields from a data source (e.g. `subnets = data.aws_subnets.public.ids`). Affects `forge.subnets`, `forge.security_groups`, `forge.allow_buckets`, `forge.instance_types`, `allow_buckets`, `security_groups`, `compute_jobs_machine_type`, `network_tags`, and `container_reg_ids` across AWS/Azure/GCP compute environments.

- **Compute environment in-place updates.** Updates to `name`, `credentials_id`, or `description` no longer trigger a replace.

- **AWS Batch plan validation no longer crashes on DRAGEN, EFS, or Fusion Snapshots.** Field-dependency errors on `forge.dragen_*`, `forge.efs_create`, `forge.ebs_block_size`, and `fusion_snapshots` now surface as readable plan-time messages instead of path-expression crashes.

- **`pipeline` is now required on launch requests.** Previously optional on `seqera_pipeline`, `seqera_workflows`, and `seqera_action`; omitting it produced inconsistent 400 errors. Now enforced at plan time.

- **`workspace_id` is now read-only.** Assigned by the backend; marking it computed prevents accidental overrides.

- **No false drift on `enable_fusion` / `enable_wave` for Cloud CEs.** Fusion and Wave are hard requirements for Cloud compute environments and not user-configurable; the provider now omits them from the request and relies on the backend default, so they no longer appear as configurable fields.

- **Corrected EBS field descriptions on AWS compute environments.** `ebs_block_size` previously claimed to be the root volume — it's actually the auto-expandable scratch volume. `ebs_boot_size` (the real root volume) now has a description.

# v0.30.5

FIX:

- **Credentials** Fixed credential ID field mapping to correctly deserialize the `id` field from API responses across all credential resources.

# v0.30.4

ENHANCEMENTS:

- **Credentials** Updated provider to support `TOWER_ACCESS_TOKEN` Environment variable.

# v0.30.3

ENHANCEMENTS:

- **Credentials** Updated credentials to support [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) please note these are only supported in Terraform 1.11 and later.

FIX:

- **Credentials** Removed inconsistent value of ID from credential resources resulting in an invalid result object after apply.

# v0.30.2

ENHANCEMENTS:

- **Refactored Member and Participant Resources** - Updated `seqera_organization_member`, `seqera_team_member`, and `seqera_workspace_participant` resources to use the new `PaginatedSearch` helper. This refactoring ensures consistent pagination behavior across all membership resources ensuring that in large organizations all resources work as intended.

# v0.30.1

FIX:

- **Compute Environment Lifecycle** - Improve the lifecycle management from Creating -> Created & Deleting -> Deleted for compatibility accross all Seqera Versions and handle both api.XXX & XXX/api endpoints.

- **Organization Member Role Management** - Fixed "Provider produced inconsistent result after apply" error when creating or updating members with non-default roles. The issue had two causes: (1) during creation, the desired role from the plan was being overwritten before the role update logic executed, and (2) during updates, eventual consistency in the API meant the list endpoint returned stale role data. The provider now saves the desired role before any API operations and preserves it after updates.

- **Workspace Participant Role Management** - Fixed "Provider produced inconsistent result after apply" error when creating or updating participants with non-default roles. Applied the same fixes as organization members: saving desired role before API operations and preserving it after updates to avoid eventual consistency issues.

- **Team Member Unnecessary Replacements** - Fixed issue where `seqera_team_member` resources were forcing unnecessary replacements when computed fields (role, avatar, name, etc.) changed externally. Added `UseStateForUnknown()` plan modifiers to all computed fields to prevent drift in read-only attributes from triggering resource recreation.

- **Computed Field Plan Modifiers** - Added `UseStateForUnknown()` plan modifiers to all computed fields in `seqera_organization_member`, `seqera_team_member`, and `seqera_workspace_participant` resources to prevent Terraform from forcing replacements when only read-only fields change.

- **Member Lookup Optimization** - Optimized all operations (Create, Read, Update) for `seqera_organization_member`, `seqera_team_member`, and `seqera_workspace_participant` resources to use ID-based filtering instead of email search when the ID is available. This eliminates unnecessary email lookup latency on every API call after initial creation, significantly improving performance and reducing API load. Email search is now only used during import operations when the ID is not yet known.

- **Organization Member Role Validation** - Fixed role validation for `seqera_organization_member` resource. The valid roles are now correctly set to: owner, member, view. Previously incorrectly allowed "collaborator" which is not a valid organization role.

# v0.30.0

FEATURES:

- **New Resource:** `seqera_workspace_participant` - Manage workspace participants with role assignment. Supports adding organization members to workspaces with roles: owner, admin, maintain, launch, or view.
- **New Resource:** `seqera_organization_member` - Manage organization members with role assignment. Supports adding users to organizations with roles: owner, member, or collaborator.
- **New Resource:** `seqera_team_member` - Manage team members. Supports adding organization members to teams for collective workspace access management.
- **New Resource:** `seqera_dataset_version` - Upload and manage dataset versions. Supports file uploads with header detection and SHA256 hash tracking for change detection.

- **New Data Source:** `seqera_organization_member` - Look up organization member by email. Returns member details including member_id, user_id, username, name, role, and avatar.
- **New Data Source:** `seqera_workspace` - Look up workspace by name. Returns workspace details including workspace_id, full_name, description, and visibility.
- **New Data Source:** `seqera_workspace_participant` - Look up workspace participant by email. Returns participant details including participant_id, member_id, username, name, and role.
- **New Data Source:** `seqera_pipeline` - Look up pipeline by name. Returns pipeline details including pipeline_id, description, repository, and creator information.
- **New Data Source:** `seqera_pipeline_secret` - Look up pipeline secret by name. Returns secret details including secret_id and timestamps.
- **New Data Source:** `seqera_organization` - Look up Organization by name. Returns Organization details including org_id, full_name, description

ENHANCEMENTS:

- **Resource Import Support**: All new resources support import via composite IDs:

  - `seqera_organization_member`: `org_id/email`
  - `seqera_workspace_participant`: `org_id/workspace_id/email`
  - `seqera_team_member`: `org_id/team_id/email`
  - `seqera_dataset_version`: `workspace_id/dataset_id/version`

- **Flexible User Identification**: `seqera_workspace_participant` and `seqera_team_member` resources accept either `member_id` or `email` for identifying users, with proper validation ensuring exactly one is specified.

- **File Change Detection**: `seqera_dataset_version` includes a computed `file_hash` attribute (SHA256) that triggers resource replacement when file content changes.

---

# v0.26.5

FIX:

- **Credentials Resources** - Fixed an issue where the `base_url` field was not being returned in API responses for GitHub, GitLab, Gitea, Bitbucket, and CodeCommit credentials, preventing the URL from displaying correctly in the Seqera Platform UI.
- **GitHub Credentials** - Fixed an issue where the GitHub Personal Access Token field was using incorrect API field name `accessToken` instead of `password`, resulting in invalid credentials.
- **CodeCommit Credentials** - Fixed an issue where AWS credential fields were using incorrect API field names `accessKey`/`secretKey` instead of `username`/`password`, resulting in authentication failures.
- **Container Registry Credentials** - Fixed an issue where the `registry` field was incorrectly marked as write-only, preventing the registry URL from being readable in API responses.
- **Google Cloud Credentials** - Fixed critical issue where the service account JSON (`data` field) was not being sent in API requests, causing credential creation to fail. Added internal `keyType` field to SDK models to enable proper code generation while keeping it hidden from Terraform schema and documentation.
- **Kubernetes Credentials** - Fixed critical issue where authentication fields (`token`, `certificate`, `private_key`) were not being sent in API requests, causing credential creation to fail. Added internal `keyType` field to SDK models to enable proper code generation while keeping it hidden from Terraform schema and documentation.
- **SSH Credentials** - Improved implementation by hiding internal `key_type` field from Terraform schema and documentation while maintaining correct API request generation. This field is now only present in SDK models for code generation purposes.

# v0.26.4

FIX:

- **Compute Environments** Added validation for compute and head job targetting of environment variables.
- **AWS Credentials** Allowed the ommission of Secret Key & Access Key values when using a role.

# v0.26.3

FEATURES:

- **Seqera Action Resource** Cleaned up the resource removing unused fields.

FIX:

- **Seqera Credentials Resource** Added missing username fields.

# v0.26.2

FEATURES:

- **New Data Source:** `seqera_credentials` - Lists all credentials with optional workspace filtering. Returns credential `id`, `name`, and `provider_type` for each credential. Use Terraform locals with `for` expressions to filter by provider type or name (e.g., `local.creds["credential-name"].id`)
- **New Data Source:** `seqera_data_links` - Lists all data links with optional workspace filtering. Returns data link `id`, `name`, `provider`, `resource_ref`, and `region` for each data link. Use Terraform locals with `for` expressions to filter by provider type, region, or name:

  ```hcl
  data "seqera_data_links" "all" {
    workspace_id = seqera_workspace.my_workspace.id
  }

  locals {
    # Index by name for easy lookup
    datalinks = {
      for dl in data.seqera_data_links.all.data_links : dl.name => dl
    }

    # Filter AWS data links in us-east-1
    aws_us_east_1 = {
      for dl in data.seqera_data_links.all.data_links : dl.name => dl
      if dl.provider == "aws" && dl.region == "us-east-1"
    }

    # Filter by provider
    aws_datalinks = {
      for dl in data.seqera_data_links.all.data_links : dl.name => dl
      if dl.provider == "aws"
    }
  }

  # Access: local.datalinks["my-s3-bucket"].id
  ```

ENHANCEMENTS:

- **Data Sources**: Removed automatic data source generation for all resources. Resources now only support the read operation for state management. This simplifies the provider API surface and reduces confusion between resources and data sources.

- **AWS Batch Compute Environments**: Updated `dispose_on_deletion` documentation to clarify that AWS credentials must have appropriate permissions to delete resources (Batch compute environments, job queues, launch templates, IAM roles, instance profiles, FSx/EFS file systems) when this flag is enabled.

# v0.26.1

FEATURES:

- **Credentials**: Credentials now use `.id` as an identifier vs `.credentials_id` you will have to update references to these in the code base and use terraform refresh.

- **Compute Environments**: Credentials now use `.id` as an identifier vs `.compute_env_id` you will have to update references to these in the code base and use terraform refresh.

ENHANCEMENTS:

- **Studios**: The `configuration` block is now required to prevent backend errors. GPU field defaults to 0 (disabled) when not specified.

- **Studios**: Added `environment` field in configuration for setting studio-specific environment variables. Variable names must contain only alphanumeric and underscore characters, and cannot begin with a number.

- **Studios**: Added varios examples showing:

  - Minimal studio with empty configuration
  - Conda environment setup using both heredoc and yamlencode() approaches
  - Resource label integration
  - Mounted data configuration
  - Custom environment variables

- **Studios**: GPU field now has clear description: "Set to 0 to disable GPU or 1 to enable GPU"

# v0.26.0

FEATURES:

- **New Resource:** `seqera_aws_batch_ce` - AWS Batch-specific compute environment resource
- **New Resource:** `seqera_aws_credential` - AWS credentials
- **New Resource:** `seqera_azure_credential` - Azure credentials
- **New Resource:** `seqera_bitbucket_credential` - Bitbucket credentials
- **New Resource:** `seqera_codecommit_credential` - AWS CodeCommit credentials
- **New Resource:** `seqera_container_registry_credential` - Container registry credentials
- **New Resource:** `seqera_gitea_credential` - Gitea credentials
- **New Resource:** `seqera_github_credential` - GitHub credentials
- **New Resource:** `seqera_gitlab_credential` - GitLab credentials
- **New Resource:** `seqera_google_credential` - Google Cloud Platform credentials
- **New Resource:** `seqera_kubernetes_credential` - Kubernetes credentials
- **New Resource:** `seqera_ssh_credential` - SSH credentials
- **New Resource:** `seqera_tower_agent_credential` - Tower Agent credentials

ENHANCEMENTS:

- **Wave validation**: When `enable_wave` is set to `true`, `enable_fusion` must be explicitly configured (cannot be null). Wave containers work with or without Fusion2, but the configuration must be explicit to avoid ambiguity.

- **Fusion validation**: Enforces two key rules for AWS Batch configurations:
  - When Fusion2 (`enable_fusion=true`) is enabled, Wave (`enable_wave=true`) must also be enabled, as Fusion2 depends on Wave for container management
  - When both Forge and Fusion2 are enabled, `cli_path` must not be set, as Forge manages the CLI path automatically
- Compute environment behaviour mirrors platform UI

- **Label name validation**: Label names must be 1-39 alphanumeric characters, can contain dashes (`-`) or underscores (`_`) as separators, and must start and end with alphanumeric characters (e.g., `environment`, `my-label`, `test_123`)

- **Label default validation**: The `is_default` attribute can only be set to `true` when `resource` is also `true`, as only resource labels can be automatically applied to new resources

- **Schema cleanup for `seqera_pipeline`**: Removed 20+ runtime and computed fields that should not be managed by Terraform:

  - Removed transient fields: `userLastName`, `orgId`, `orgName`, `workspaceName`, `deleted`, `lastUpdated`, `labels`, `computeEnv`, optimization-related fields
  - Removed computed fields: `visibility` (inherited from workspace), repository metadata fields (discovered from git repository)
  - Cleaned up `launch` block to only include user-configurable fields from Seqera Platform UI

- **Schema cleanup for `seqera_studios`**: Removed 20+ runtime and transient fields that should not be managed by Terraform:

  - Removed runtime state: `user`, `studioUrl`, `computeEnv`, `template`, `statusInfo`, `activeConnections`, `progress`
  - Removed timestamps: `dateCreated`, `lastUpdated`, `lastStarted`
  - Removed computed fields: `effectiveLifespanHours`, `waveBuildUrl`, `baseImage`, `customImage`, `mountedDataLinks`, `labels`
  - Removed checkpoint references: `parentCheckpoint`

- **Schema cleanup for `seqera_workflows`**: Removed 30+ runtime and execution fields that should not be managed by Terraform:

  - Removed runtime execution data: `progress`, `messages`, `jobInfo`, `platform`, `optimized`
  - Removed organizational context: `orgId`, `orgName`, `workspaceName`, `labels`
  - Removed execution metadata: `userName`, `commitId`, `scriptId`, `duration`, `exitStatus`, `success`, `manifest`, `nextflow`, `stats`, `errorMessage`, `errorReport`
  - Removed runtime paths: `projectDir`, `homeDir`, `launchDir`, `container`, `containerEngine`, `scriptFile`
  - Cleaned up `launch` block to remove internal fields: `sessionId`, `resumeDir`, `resumeCommitId`, `launchContainer`, `optimizationId`, `optimizationTargets`, `dateCreated`

- **Schema cleanup for `seqera_action`**: Removed 5 runtime and transient fields that should not be managed by Terraform:
  - Removed runtime event data: `event` (last event that triggered the action)
  - Removed timestamps: `lastSeen`, `dateCreated`, `lastUpdated`
  - Removed runtime label associations: `labels` (managed separately)

DEPRECATIONS:

The following items have been deprecated and will be getting replaced with suitable alternatives.

- **Deprecated Resource:** `seqera_compute_env` - Being replaced with compute environment specific resources (e.g., `seqera_aws_batch_ce`)
- **Deprecated Resource:** `seqera_credential` - Replaced with credential-specific resources (e.g., `seqera_aws_credential`, `seqera_github_credential`)
- **Deprecated Resource:** `seqera_aws_compute_env` - This has been renamed to `seqera_aws_batch_ce`
  - for users of `seqera_aws_compute_env` it is possible to use terraform state mv to `seqera_aws_batch_ce`

BUGFIXES:

- [85](https://github.com/seqeralabs/terraform-provider-seqera/issues/85) - CE region marked as optional
- [77](https://github.com/seqeralabs/terraform-provider-seqera/issues/77) - Value Conversion Erro
- [68](https://github.com/seqeralabs/terraform-provider-seqera/issues/68) - Terraform does not wait for a new TowerForge Compute Environment to become available
- [#83](https://github.com/seqeralabs/terraform-provider-seqera/issues/83) - Fixed `seqera_pipeline` resource to make `compute_env_id` and `work_dir` optional in the `launch` block
- [#81](https://github.com/seqeralabs/terraform-provider-seqera/issues/81) - Fixed `seqera_studios` documentation to clarify that `memory` is measured in megabytes (MB), not gigabytes
- [#67](https://github.com/seqeralabs/terraform-provider-seqera/issues/67)- Fixed field name typo: `nvnme_storage_enabled` renamed to `nvme_storage_enabled` in AWS Batch compute environments with automatic state migration
