package stateupgraders

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// CustomroleStateUpgraderV1 upgrades seqera_custom_role state from v1, where
// `permissions` was a list, to the current schema, where it is a set (issue
// #329). Both are stored as a JSON array of strings, so no value transform is
// needed: re-decoding against the current schema turns the array into a set.
// See docs-internal/STATE_UPGRADER_GUIDE.md.
func CustomroleStateUpgraderV1(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
	upgradeToCurrentSchema("seqera_custom_role", req, resp, nil)
}
