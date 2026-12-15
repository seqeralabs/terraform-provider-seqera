---
page_title: "seqera_azure_cloud_ce Resource - terraform-provider-seqera"
subcategory: "Compute Environments"
description: |-
  Manage Azure Cloud compute environments in Seqera platform.
  Azure Cloud compute environments execute Nextflow pipelines directly on
  Azure VMs managed by Seqera. Use this resource for long-running or
  interactive workloads where Seqera provisions and manages the underlying
  compute instances directly (rather than via Azure Batch).
---

# seqera_azure_cloud_ce (Resource)

Manage Azure Cloud compute environments in Seqera platform.

Azure Cloud compute environments execute Nextflow pipelines directly on
Azure VMs managed by Seqera. Use this resource for long-running or
interactive workloads where Seqera provisions and manages the underlying
compute instances directly (rather than via Azure Batch).

## Example Usage

```terraform
# Minimal Azure Cloud compute environment.
# Nextflow runs directly on Azure VMs managed by Seqera (no Batch service).
resource "seqera_azure_cloud_ce" "minimal" {
  name           = "azure-cloud-minimal"
  workspace_id   = data.seqera_workspace.main.id
  credentials_id = seqera_azure_credential.main.credentials_id

  config = {
    region          = "eastus"
    work_dir        = "az://my-container/work"
    subscription_id = "00000000-0000-0000-0000-000000000000"
    instance_type   = "Standard_D4s_v3"
  }
}
```

### Intelligent Compute

```terraform
# Seqera Intelligent Compute (Preview) distributes tasks across multiple Azure
# VMs with optimised scheduling.
resource "seqera_azure_cloud_ce" "intelligent" {
  name           = "azure-cloud-intelligent"
  workspace_id   = data.seqera_workspace.main.id
  credentials_id = seqera_azure_credential.main.credentials_id

  config = {
    region          = "eastus"
    work_dir        = "az://my-container/work"
    subscription_id = "00000000-0000-0000-0000-000000000000"
    instance_type   = "Standard_D4s_v5"

    intelligent_compute_enabled = true
    intelligent_compute_config = {
      provisioning_model = "spotFirst" # spot | spotFirst | ondemand

      # Restrict the VM sizes the scheduler may use. Omit to let it pick the
      # most cost-optimal sizes per task. Each entry is a full VM size name,
      # or a glob with `*`. A bare `Standard` matches every size.
      machine_types = [
        "Standard_D4s_v5", # exactly this size
        "Standard_E*s_v5", # memory-optimised Esv5 sizes and variants such as Edsv5
      ]
    }
  }
}
```

### Log Analytics

```terraform
# Azure Cloud with telemetry forwarded to a Log Analytics workspace.
# Use this when you want pipeline logs queryable in Azure Monitor.
resource "seqera_azure_cloud_ce" "log_analytics" {
  name           = "azure-cloud-logs"
  workspace_id   = data.seqera_workspace.main.id
  credentials_id = seqera_azure_credential.main.credentials_id

  config = {
    region                   = "eastus"
    work_dir                 = "az://my-container/work"
    subscription_id          = "00000000-0000-0000-0000-000000000000"
    instance_type            = "Standard_D4s_v3"
    log_workspace_id         = "/subscriptions/.../resourceGroups/rg/providers/Microsoft.OperationalInsights/workspaces/my-law"
    log_table_name           = "SeqeraNextflowLogs"
    data_collection_endpoint = "https://my-dce-xxxx.eastus-1.ingest.monitor.azure.com"
    data_collection_rule_id  = "/subscriptions/.../resourceGroups/rg/providers/Microsoft.Insights/dataCollectionRules/seqera-dcr"
  }
}
```

### Managed Identity

```terraform
# Azure Cloud with a user-assigned managed identity for VM authentication.
# The credential resource can still use shared keys or Entra service principal;
# the managed identity here is the *runtime* identity attached to each VM.
resource "seqera_azure_cloud_ce" "managed_identity" {
  name           = "azure-cloud-mi"
  workspace_id   = data.seqera_workspace.main.id
  credentials_id = seqera_azure_credential.main.credentials_id

  config = {
    region                     = "eastus"
    work_dir                   = "az://my-container/work"
    subscription_id            = "00000000-0000-0000-0000-000000000000"
    resource_group             = "my-resource-group"
    instance_type              = "Standard_D4s_v3"
    managed_identity_client_id = "00000000-0000-0000-0000-000000000000"
    managed_identity_id        = "/subscriptions/.../resourceGroups/rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/seqera-vm"
  }
}
```

### Networking

```terraform
# Azure Cloud in an existing virtual network instead of one Seqera creates.
# Use this for private connectivity to other Azure resources, or in a region
# without the StandardV2 NAT gateway Seqera uses for the network it creates.
resource "seqera_azure_cloud_ce" "networking" {
  name           = "azure-cloud-vnet"
  workspace_id   = data.seqera_workspace.main.id
  credentials_id = seqera_azure_credential.main.credentials_id

  config = {
    region          = "eastus"
    work_dir        = "az://my-container/work"
    subscription_id = "00000000-0000-0000-0000-000000000000"
    instance_type   = "Standard_D4s_v5"

    # The virtual network must be in `region`.
    network_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-network-rg/providers/Microsoft.Network/virtualNetworks/my-vnet"

    # Names (not resource IDs) of subnets in that network. Instances launch in
    # the first one. Omit to use a subnet discovered in the network.
    subnets = ["compute"]
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `config` (Attributes) Requires replacement if changed. (see [below for nested schema](#nestedatt--config))
- `credentials_id` (String) Azure credentials identifier
- `name` (String) A unique name for this compute environment. Use only alphanumeric, dash, and underscore characters.
- `workspace_id` (Number) Workspace numeric identifier. Requires replacement if changed.

### Optional

- `description` (String) Optional description of the compute environment
- `fusion_metrics_collection_enabled` (Boolean) Enable Fusion metrics collection for this compute environment. Can be changed
in place without replacing the compute environment.
- `label_ids` (List of Number) Requires replacement if changed.

### Read-Only

- `compute_env_id` (String) Compute environment string identifier
- `date_created` (String) Timestamp when the compute environment was created
- `id` (String) Unique identifier for the compute environment
- `last_updated` (String) Timestamp when the compute environment was last updated
- `last_used` (String) Timestamp when the compute environment was last used
- `org_id` (Number)
- `platform` (String) Azure platform type. Always "azure-cloud" for this resource — set by the provider, not user-configurable. Default: "azure-cloud"
- `status` (String) Compute environment status

<a id="nestedatt--config"></a>
### Nested Schema for `config`

Required:

- `region` (String) Azure region where the compute environment will be created.
Examples: eastus, westus2, northeurope
Requires replacement if changed.
- `work_dir` (String) Azure Blob Storage container path for Nextflow work directory.
Format: az://container-name/path
Requires replacement if changed.

Optional:

- `boot_disk_size_gb` (Number) OS disk size in GB for the head node instance, between 50 and 4095 (inclusive). When omitted, Azure uses the default disk size for the VM image. Requires replacement if changed.
- `data_collection_endpoint` (String) Azure Monitor data collection endpoint URL for diagnostic telemetry. Requires replacement if changed.
- `data_collection_rule_id` (String) Azure Monitor data collection rule resource ID associated with the endpoint. Requires replacement if changed.
- `environment` (Attributes List) Array of environment variables for the compute environment.
Each variable can target the head node, compute nodes, or both.
Requires replacement if changed. (see [below for nested schema](#nestedatt--config--environment))
- `fusion_version` (String) Fusion version used by launches on this compute environment. Must exist in the system catalog and be compatible with the deployed services. When omitted, the catalog default Fusion version is used. Requires `override_nextflow_fusion_version = true`. Requires replacement if changed.
- `global_cache_enabled` (Boolean) Whether the Nextflow Global Cache is enabled for this compute environment. Requires replacement if changed.
- `global_cache_path` (String) Object storage folder used as the Nextflow Global Cache location. Requires replacement if changed.
- `instance_type` (String) Azure VM size for compute instances (e.g., Standard_D4s_v3, Standard_F8s_v2). Requires replacement if changed.
- `intelligent_compute_config` (Attributes) Requires replacement if changed. (see [below for nested schema](#nestedatt--config--intelligent_compute_config))
- `intelligent_compute_enabled` (Boolean) Enable Seqera Intelligent Compute (Preview).
When `true`, tasks are distributed across multiple Azure VMs with
optimized scheduling and resource allocation. When `false` (default),
all tasks run on a single instance (Classic mode).

`intelligent_compute_config` is optional in both modes: leave it null
to accept the platform defaults, or provide it (only when
`intelligent_compute_enabled = true`) to override the scheduler settings.
Requires replacement if changed.
- `key_vault_url` (String) Azure Key Vault URL used to store pipeline secrets. When omitted, the installation default is used. Requires replacement if changed.
- `log_table_name` (String) Azure Log Analytics table name for execution logs. Requires replacement if changed.
- `log_workspace_id` (String) Azure Log Analytics workspace ID for execution logs. Requires replacement if changed.
- `managed_identity_client_id` (String) Azure managed identity client ID for compute instances. Requires replacement if changed.
- `managed_identity_id` (String) Azure managed identity resource ID for compute instances. Requires replacement if changed.
- `network_id` (String) Resource ID of an existing Azure virtual network for compute instances,
in the compute environment's region. When omitted, Seqera creates a
virtual network for the compute environment. Required when using
private network isolation.
Requires replacement if changed.
- `nextflow_config` (String) Nextflow configuration settings that override repository defaults.
Applied globally to all pipelines launched in this compute environment.
Requires replacement if changed.
- `override_nextflow_fusion_version` (Boolean) Whether launches on this compute environment override the Fusion version provided by the Nextflow launcher container. When false or null, the container default is used and fusionVersion is ignored. Applies only when Wave and Fusion v2 are enabled. Requires replacement if changed.
- `post_run_script` (String) Add a script that executes after all Nextflow processes have completed. See [Pre and post-run scripts](https://docs.seqera.io/platform-cloud/launch/advanced#pre-and-post-run-scripts). Requires replacement if changed.
- `pre_run_script` (String) Add a script that executes in the nf-launch script prior to invoking Nextflow processes. See [Pre and post-run scripts](https://docs.seqera.io/platform-cloud/launch/advanced#pre-and-post-run-scripts). Requires replacement if changed.
- `subnets` (List of String) Requires replacement if changed.
- `subscription_id` (String) Azure subscription ID where compute resources will be created. Requires replacement if changed.

Read-Only:

- `resource_group` (String) Read-only. The Forge-created resource group that holds the compute
environment's resources (named `TowerForge-<ce-name>-<id>`).
Forge always provisions its own RG at the subscription scope and
ignores any user-supplied value, so this field is computed by the
backend rather than configured.

<a id="nestedatt--config--environment"></a>
### Nested Schema for `config.environment`

Optional:

- `compute` (Boolean) Whether this environment variable should be applied to compute/worker nodes.
At least one of 'head' or 'compute' must be set to true. Both can be true to target both environments.
Requires replacement if changed.
Default: false; Requires replacement if changed.
- `head` (Boolean) Whether this environment variable should be applied to the head/master node.
At least one of 'head' or 'compute' must be set to true. Both can be true to target both environments.
Requires replacement if changed.
Default: false; Requires replacement if changed.
- `name` (String) Requires replacement if changed.
- `value` (String) Requires replacement if changed.


<a id="nestedatt--config--intelligent_compute_config"></a>
### Nested Schema for `config.intelligent_compute_config`

Optional:

- `additional_regions` (Attributes List) Regions besides the compute environment region where the Seqera
Scheduler may run the tasks of a run, each with the network its
instances use there. AWS only. A region without a network uses its
default VPC. Omit it, or set it to `[]`, to run only in the compute
environment region.
Requires replacement if changed. (see [below for nested schema](#nestedatt--config--intelligent_compute_config--additional_regions))
- `billing_export_table` (String) Fully-qualified BigQuery table holding the Cloud Billing export, as 'project.dataset.table'. Enables billed-cost retrieval for runs on this compute environment. Google Cloud only. The export is not retroactive, so cost is unavailable for runs that predate it. null means cost retrieval is unavailable. Requires replacement if changed.
- `disk_allocation` (String) Disk-allocation strategy for Intelligent Compute nodes. Set to `nvme` to
restrict to instance types that provide local SSD (NVMe) storage. Leave
unset for no local-storage requirement.
Requires replacement if changed.
- `fusion_snapshots` (Boolean) Enable Fusion snapshots so interrupted (e.g. spot-reclaimed) tasks can
resume from a snapshot instead of restarting from scratch. Not supported
on Azure compute environments.
Requires replacement if changed.
- `machine_types` (List of String) Instance types eligible for Seqera Intelligent Compute nodes.
Omit it, or set it to `[]`, to let the scheduler pick the most
cost-optimal types per task. When populated, the scheduler is
restricted to this whitelist; types outside the platform's filtered
catalog for the scheduler are accepted by the API but may produce
warnings.
Requires replacement if changed.
- `max_cpus_per_user` (Number) Maximum concurrent vCPUs a single user may hold across their runs in this compute environment. null means unlimited. Requires replacement if changed.
- `max_spot_attempts` (Number) Maximum number of Spot provisioning attempts for a task, including the
first one, before giving up on Spot capacity. `1` means a single attempt
with no retry. Only used when `provisioning_model` is `spot` or
`spotFirst` (the default).

Must be a whole number between 1 and 10 (inclusive).
Requires replacement if changed.
- `pool` (Attributes) Warm-pool configuration. When present and enabled, the scheduler keeps a
pool of idle VMs ready to absorb incoming tasks with sub-5s start latency.
Requires replacement if changed. (see [below for nested schema](#nestedatt--config--intelligent_compute_config--pool))
- `prediction_model` (String) Resource-prediction model used by Intelligent Compute to size tasks.
Suggested values: `none` (default), `qr/v1`, `qr/v2`, `qr/v3`. Any other
string is accepted.
Requires replacement if changed.
- `provisioning_model` (String) Provisioning strategy for Seqera Intelligent Compute nodes.
Case-sensitive — must be one of:
- `spotFirst` (default): try spot instances first, fall back to on-demand if capacity is unavailable. Recommended for cost.
- `spot`: spot instances only — lower cost, but jobs may be interrupted if capacity is reclaimed.
- `ondemand`: on-demand instances only — maximum reliability at a higher cost.

Note: `"onDemand"` / `"on-demand"` are rejected by the API.
Default: "spotFirst"; must be one of ["spot", "spotFirst", "ondemand"]; Requires replacement if changed.

<a id="nestedatt--config--intelligent_compute_config--additional_regions"></a>
### Nested Schema for `config.intelligent_compute_config.additional_regions`

Optional:

- `network` (Attributes) The network the instances use in this region. null means the default VPC of the region. Requires replacement if changed. (see [below for nested schema](#nestedatt--config--intelligent_compute_config--additional_regions--network))
- `region` (String) The AWS region, in lower case, e.g. `eu-west-2`. Must be in the AWS
partition and on the continent of the compute environment region.
Not Null; Requires replacement if changed.

<a id="nestedatt--config--intelligent_compute_config--additional_regions--network"></a>
### Nested Schema for `config.intelligent_compute_config.additional_regions.network`

Optional:

- `security_groups` (List of String) The security groups of the instances, in the VPC the network resolves to. null means the Seqera Scheduler creates an egress-only security group in the VPC. Requires replacement if changed.
- `subnet_ids` (List of String) The subnets the instances run in. They must belong to a single VPC and have an outbound route. Requires replacement if changed.
- `vpc_id` (String) The VPC. When subnetIds is given, it must be the VPC of the subnets. Requires replacement if changed.



<a id="nestedatt--config--intelligent_compute_config--pool"></a>
### Nested Schema for `config.intelligent_compute_config.pool`

Optional:

- `desired_warm` (Number) Target number of idle VMs to keep warm. Bounds total warm-VM cost across all of this CE's pool clusters. Requires replacement if changed.
- `enabled` (Boolean) Whether the warm pool is active for this CE. When false, the scheduler will not maintain idle VMs. Requires replacement if changed.
- `scale_to_zero_secs` (Number) Seconds of inactivity after which the warm pool scales to zero. Set to 0 to never scale to zero. Requires replacement if changed.

## Import

Import is supported using the following syntax:

In Terraform v1.5.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `id` attribute, for example:

```terraform
import {
  to = seqera_azure_cloud_ce.my_seqera_azure_cloud_ce
  id = jsonencode({
    compute_env_id = "..."
    workspace_id   = 0
  })
}
```

The [`terraform import` command](https://developer.hashicorp.com/terraform/cli/commands/import) can be used, for example:

```shell
terraform import seqera_azure_cloud_ce.my_seqera_azure_cloud_ce '{"compute_env_id": "...", "workspace_id": 0}'
```
