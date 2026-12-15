package stringvalidators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAdditionalRegionNameValidator(t *testing.T) {
	tests := []struct {
		name        string
		value       types.String
		expectError bool
	}{
		{name: "null passes", value: types.StringNull()},
		{name: "unknown passes", value: types.StringUnknown()},
		{name: "lower case passes", value: types.StringValue("eu-west-2")},
		{name: "upper case is rejected", value: types.StringValue("EU-West-2"), expectError: true},
		{name: "surrounding whitespace is rejected", value: types.StringValue(" eu-west-2 "), expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validator.StringRequest{Path: path.Root("region"), ConfigValue: tt.value}
			resp := &validator.StringResponse{}
			AdditionalRegionNameValidator().ValidateString(context.Background(), req, resp)
			if resp.Diagnostics.HasError() != tt.expectError {
				t.Fatalf("expectError=%v, got diagnostics: %v", tt.expectError, resp.Diagnostics)
			}
		})
	}
}
