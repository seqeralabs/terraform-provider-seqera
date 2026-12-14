package objectvalidators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ validator.Object = ObjectAdditionalRegionNetworkValidator{}

// ObjectAdditionalRegionNetworkValidator rejects an additional region network
// that Platform would rewrite before storing it. Platform trims vpc_id and the
// subnet and security group ids, drops blank and repeated ids, stores an empty
// list as null and a network that names nothing as null. The next refresh would
// read the rewritten value and RequiresReplaceIfConfigured would plan a
// replacement of the compute environment on every apply.
type ObjectAdditionalRegionNetworkValidator struct{}

func (v ObjectAdditionalRegionNetworkValidator) Description(_ context.Context) string {
	return "Validates that the additional region network names a VPC, subnets or security groups, " +
		"with non-empty lists of unique ids and no blank or padded values."
}

func (v ObjectAdditionalRegionNetworkValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ObjectAdditionalRegionNetworkValidator) ValidateObject(_ context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	attrs := req.ConfigValue.Attributes()
	named, unknown := false, false

	if vpcID, ok := attrs["vpc_id"].(types.String); ok {
		switch {
		case vpcID.IsUnknown():
			unknown = true
		case !vpcID.IsNull():
			if msg := idProblem(vpcID.ValueString()); msg != "" {
				resp.Diagnostics.AddAttributeError(req.Path.AtName("vpc_id"), "Invalid additional region network", "vpc_id "+msg)
			}
			named = true
		}
	}

	for _, name := range []string{"subnet_ids", "security_groups"} {
		list, ok := attrs[name].(types.List)
		if !ok {
			continue
		}
		switch {
		case list.IsUnknown():
			unknown = true
		case !list.IsNull():
			validateIDList(req.Path.AtName(name), name, list, resp)
			named = true
		}
	}

	if !named && !unknown {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid additional region network",
			"The network names no VPC, subnets or security groups, so Platform stores it as no network, "+
				"which would force a replacement of the compute environment on every apply. "+
				"Remove network to use the default VPC of the region.",
		)
	}
}

func validateIDList(p path.Path, name string, list types.List, resp *validator.ObjectResponse) {
	elements := list.Elements()
	if len(elements) == 0 {
		resp.Diagnostics.AddAttributeError(p, "Invalid additional region network",
			fmt.Sprintf("%s is empty, which Platform stores as unset and would force a replacement of the "+
				"compute environment on every apply. Remove %s instead.", name, name))
		return
	}

	seen := make(map[string]bool, len(elements))
	for i, element := range elements {
		id, ok := element.(types.String)
		if !ok || id.IsUnknown() {
			continue
		}
		if id.IsNull() {
			resp.Diagnostics.AddAttributeError(p.AtListIndex(i), "Invalid additional region network",
				fmt.Sprintf("%s must not contain null.", name))
			continue
		}
		value := id.ValueString()
		if msg := idProblem(value); msg != "" {
			resp.Diagnostics.AddAttributeError(p.AtListIndex(i), "Invalid additional region network",
				fmt.Sprintf("%s entry %s", name, msg))
			continue
		}
		if seen[value] {
			resp.Diagnostics.AddAttributeError(p.AtListIndex(i), "Invalid additional region network",
				fmt.Sprintf("%s lists %q more than once. Platform drops repeated ids, which would force a "+
					"replacement of the compute environment on every apply.", name, value))
		}
		seen[value] = true
	}
}

// idProblem describes why Platform would rewrite an id, or returns "".
func idProblem(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "is blank, which Platform stores as unset and would force a replacement of the compute " +
			"environment on every apply. Remove it instead."
	}
	if trimmed != value {
		return fmt.Sprintf("%q has surrounding whitespace, which Platform trims and would force a replacement "+
			"of the compute environment on every apply. Write %q.", value, trimmed)
	}
	return ""
}

// AdditionalRegionNetworkValidator returns a validator that rejects an
// additional region network Platform would store differently.
func AdditionalRegionNetworkValidator() validator.Object {
	return ObjectAdditionalRegionNetworkValidator{}
}
