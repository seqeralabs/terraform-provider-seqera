package objectvalidators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var networkAttrTypes = map[string]attr.Type{
	"vpc_id":          types.StringType,
	"subnet_ids":      types.ListType{ElemType: types.StringType},
	"security_groups": types.ListType{ElemType: types.StringType},
}

func ids(values ...string) types.List {
	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = types.StringValue(v)
	}
	return types.ListValueMust(types.StringType, elements)
}

func network(vpcID types.String, subnetIDs, securityGroups types.List) types.Object {
	return types.ObjectValueMust(networkAttrTypes, map[string]attr.Value{
		"vpc_id":          vpcID,
		"subnet_ids":      subnetIDs,
		"security_groups": securityGroups,
	})
}

func TestAdditionalRegionNetworkValidator(t *testing.T) {
	nullList := types.ListNull(types.StringType)
	unknownList := types.ListUnknown(types.StringType)

	tests := []struct {
		name        string
		value       types.Object
		wantErrors  int
		wantErrPath path.Path
	}{
		{name: "null network passes", value: types.ObjectNull(networkAttrTypes)},
		{name: "unknown network passes", value: types.ObjectUnknown(networkAttrTypes)},
		{name: "vpc only passes", value: network(types.StringValue("vpc-1"), nullList, nullList)},
		{name: "subnets and security groups pass", value: network(types.StringNull(), ids("subnet-1", "subnet-2"), ids("sg-1"))},
		{name: "unknown subnets pass", value: network(types.StringNull(), unknownList, nullList)},
		{
			name:        "empty network is rejected",
			value:       network(types.StringNull(), nullList, nullList),
			wantErrors:  1,
			wantErrPath: path.Root("network"),
		},
		{
			name:        "blank vpc_id is rejected",
			value:       network(types.StringValue("  "), ids("subnet-1"), nullList),
			wantErrors:  1,
			wantErrPath: path.Root("network").AtName("vpc_id"),
		},
		{
			name:        "padded vpc_id is rejected",
			value:       network(types.StringValue(" vpc-1"), nullList, nullList),
			wantErrors:  1,
			wantErrPath: path.Root("network").AtName("vpc_id"),
		},
		{
			name:        "empty subnet_ids is rejected",
			value:       network(types.StringValue("vpc-1"), ids(), nullList),
			wantErrors:  1,
			wantErrPath: path.Root("network").AtName("subnet_ids"),
		},
		{
			name:        "repeated subnet id is rejected",
			value:       network(types.StringNull(), ids("subnet-1", "subnet-1"), nullList),
			wantErrors:  1,
			wantErrPath: path.Root("network").AtName("subnet_ids").AtListIndex(1),
		},
		{
			name:        "blank security group is rejected",
			value:       network(types.StringNull(), nullList, ids("sg-1", "")),
			wantErrors:  1,
			wantErrPath: path.Root("network").AtName("security_groups").AtListIndex(1),
		},
		{
			name:        "padded security group is rejected",
			value:       network(types.StringNull(), nullList, ids("sg-1 ")),
			wantErrors:  1,
			wantErrPath: path.Root("network").AtName("security_groups").AtListIndex(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validator.ObjectRequest{Path: path.Root("network"), ConfigValue: tt.value}
			resp := &validator.ObjectResponse{}
			AdditionalRegionNetworkValidator().ValidateObject(context.Background(), req, resp)

			errs := resp.Diagnostics.Errors()
			if len(errs) != tt.wantErrors {
				t.Fatalf("got %d errors, want %d: %v", len(errs), tt.wantErrors, resp.Diagnostics)
			}
			if tt.wantErrors == 0 {
				return
			}
			withPath, ok := errs[0].(interface{ Path() path.Path })
			if !ok {
				t.Fatalf("error has no attribute path: %v", errs[0])
			}
			if !withPath.Path().Equal(tt.wantErrPath) {
				t.Errorf("error path = %s, want %s", withPath.Path(), tt.wantErrPath)
			}
		})
	}
}
