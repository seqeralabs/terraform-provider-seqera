package provider

import (
	"context"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/seqeralabs/terraform-provider-seqera/internal/stateupgraders"
)

// TestCustomRolePermissionsIsSet guards issue #329: Platform returns a role's
// permissions in grant-insertion order, so a list attribute showed a perpetual
// reorder diff. As a set, the order is irrelevant.
func TestCustomRolePermissionsIsSet(t *testing.T) {
	ctx := context.Background()
	resp := &resource.SchemaResponse{}
	NewCustomRoleResource().Schema(ctx, resource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema errors: %v", resp.Diagnostics)
	}

	permAttr, ok := resp.Schema.Attributes["permissions"]
	if !ok {
		t.Fatal("permissions attribute missing")
	}
	if _, ok := permAttr.(schema.SetAttribute); !ok {
		t.Fatalf("permissions is %T, want schema.SetAttribute", permAttr)
	}

	// Two sets with the same members in different orders must be equal.
	a := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("workspace:read"), types.StringValue("label:write")})
	b := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("label:write"), types.StringValue("workspace:read")})
	if !a.Equal(b) {
		t.Fatal("sets with the same members in a different order are not equal")
	}
}

// TestCustomRoleUpgrade_PermissionsListBecomesSet runs both registered
// seqera_custom_role upgraders over state written while `permissions` was a
// list, and checks the result decodes strictly against the current (set)
// schema with every permission preserved.
func TestCustomRoleUpgrade_PermissionsListBecomesSet(t *testing.T) {
	ctx := context.Background()
	upgraders := map[string]func(context.Context, resource.UpgradeStateRequest, *resource.UpgradeStateResponse){
		"v0": stateupgraders.CustomroleStateUpgraderV0,
		"v1": stateupgraders.CustomroleStateUpgraderV1,
	}

	for name, upgrade := range upgraders {
		t.Run(name, func(t *testing.T) {
			prior := map[string]interface{}{
				"org_id":        float64(123),
				"name":          "example-role",
				"description":   "Example",
				"is_predefined": false,
				"permissions":   []interface{}{"workspace:read", "credentials:read", "label:write"},
			}

			state := runUpgraderAgainstSchema(t, NewCustomRoleResource, upgrade, prior)

			var permissions types.Set
			if diags := state.GetAttribute(ctx, path.Root("permissions"), &permissions); diags.HasError() {
				t.Fatalf("reading permissions: %v", diags)
			}
			if !permissions.Type(ctx).TerraformType(ctx).Is(tftypes.Set{}) {
				t.Fatalf("permissions decoded as %s, want a set", permissions.Type(ctx))
			}

			var got []string
			if diags := permissions.ElementsAs(ctx, &got, false); diags.HasError() {
				t.Fatalf("reading permission elements: %v", diags)
			}
			sort.Strings(got)
			want := []string{"credentials:read", "label:write", "workspace:read"}
			if len(got) != len(want) {
				t.Fatalf("permissions = %v, want %v", got, want)
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("permissions = %v, want %v", got, want)
				}
			}

			var name types.String
			state.GetAttribute(ctx, path.Root("name"), &name)
			if name.ValueString() != "example-role" {
				t.Fatalf("name = %q, want preserved", name.ValueString())
			}
		})
	}
}
