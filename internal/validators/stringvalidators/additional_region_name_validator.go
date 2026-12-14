package stringvalidators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ validator.String = StringAdditionalRegionNameValidator{}

// StringAdditionalRegionNameValidator rejects an additional region that
// Platform would rewrite before storing it. Platform trims and lowercases the
// region, so a value such as "EU-West-2" would be read back as "eu-west-2" and
// RequiresReplaceIfConfigured would then plan a replacement on every apply.
type StringAdditionalRegionNameValidator struct{}

func (v StringAdditionalRegionNameValidator) Description(_ context.Context) string {
	return "Validates that the additional region is in lower case, with no surrounding whitespace."
}

func (v StringAdditionalRegionNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v StringAdditionalRegionNameValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	normalized := strings.ToLower(strings.TrimSpace(value))
	if value == normalized {
		return
	}

	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Invalid additional region",
		fmt.Sprintf("Write the region as %q: Platform stores it in lower case with no surrounding whitespace, "+
			"so %q would force a replacement of the compute environment on every apply.", normalized, value),
	)
}

// AdditionalRegionNameValidator returns a validator that rejects an additional
// region Platform would store differently.
func AdditionalRegionNameValidator() validator.String {
	return StringAdditionalRegionNameValidator{}
}
