package objectvalidators

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ validator.Object = ObjectAdditionalRegionsAwsOnlyValidator{}

// ObjectAdditionalRegionsAwsOnlyValidator enforces that
// intelligent_compute_config.additional_regions is unset on cloud platforms
// other than AWS. Multi-region scheduling is only implemented by the AWS
// backend; the field lives on the shared SchedConfig schema and so cannot be
// dropped for a single platform, and this validator rejects a configured
// value at plan time rather than letting the API reject or ignore it.
type ObjectAdditionalRegionsAwsOnlyValidator struct{}

func (v ObjectAdditionalRegionsAwsOnlyValidator) Description(_ context.Context) string {
	return "Validates that intelligent_compute_config.additional_regions is unset on platforms other than AWS Cloud."
}

func (v ObjectAdditionalRegionsAwsOnlyValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ObjectAdditionalRegionsAwsOnlyValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var additionalRegions types.List
	regionsPath := req.Path.AtName("intelligent_compute_config").AtName("additional_regions")
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, regionsPath, &additionalRegions)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only a configured, non-empty list is rejected; null/unknown/[] is fine.
	if additionalRegions.IsNull() || additionalRegions.IsUnknown() || len(additionalRegions.Elements()) == 0 {
		return
	}

	resp.Diagnostics.AddAttributeError(
		regionsPath,
		"Unsupported additional_regions",
		"`additional_regions` is only supported on AWS Cloud compute environments. "+
			"Remove it from this compute environment.",
	)
}

// AdditionalRegionsAwsOnlyValidator returns a validator that rejects a
// configured intelligent_compute_config.additional_regions.
func AdditionalRegionsAwsOnlyValidator() validator.Object {
	return ObjectAdditionalRegionsAwsOnlyValidator{}
}
