package objectvalidators

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// regionsState describes the additional_regions attribute under test.
type regionsState int

const (
	regionsNull regionsState = iota
	regionsUnknown
	regionsEmpty
	regionsSet
)

// makeAdditionalRegionsRequest builds a validator.ObjectRequest for a `config`
// object carrying a nested intelligent_compute_config.additional_regions, the
// shape the validator sees when attached to AzCloudConfig / GoogleCloudConfig.
func makeAdditionalRegionsRequest(t *testing.T, schedConfigNull bool, state regionsState) validator.ObjectRequest {
	t.Helper()

	regionTfType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"region": tftypes.String}}
	listTfType := tftypes.List{ElementType: regionTfType}
	schedTfType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"additional_regions": listTfType}}
	configTfType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"intelligent_compute_config": schedTfType}}
	rootTfType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"config": configTfType}}

	regionAttrTypes := map[string]attr.Type{"region": types.StringType}
	regionType := types.ObjectType{AttrTypes: regionAttrTypes}
	schedAttrTypes := map[string]attr.Type{"additional_regions": types.ListType{ElemType: regionType}}

	var listRaw tftypes.Value
	var listValue types.List
	switch state {
	case regionsNull:
		listRaw = tftypes.NewValue(listTfType, nil)
		listValue = types.ListNull(regionType)
	case regionsUnknown:
		listRaw = tftypes.NewValue(listTfType, tftypes.UnknownValue)
		listValue = types.ListUnknown(regionType)
	case regionsEmpty:
		listRaw = tftypes.NewValue(listTfType, []tftypes.Value{})
		listValue = types.ListValueMust(regionType, []attr.Value{})
	case regionsSet:
		listRaw = tftypes.NewValue(listTfType, []tftypes.Value{
			tftypes.NewValue(regionTfType, map[string]tftypes.Value{
				"region": tftypes.NewValue(tftypes.String, "eu-west-2"),
			}),
		})
		listValue = types.ListValueMust(regionType, []attr.Value{
			types.ObjectValueMust(regionAttrTypes, map[string]attr.Value{"region": types.StringValue("eu-west-2")}),
		})
	}

	schedRaw := tftypes.NewValue(schedTfType, map[string]tftypes.Value{"additional_regions": listRaw})
	schedValue := types.ObjectValueMust(schedAttrTypes, map[string]attr.Value{"additional_regions": listValue})
	if schedConfigNull {
		schedRaw = tftypes.NewValue(schedTfType, nil)
		schedValue = types.ObjectNull(schedAttrTypes)
	}
	configRaw := tftypes.NewValue(configTfType, map[string]tftypes.Value{"intelligent_compute_config": schedRaw})
	rootRaw := tftypes.NewValue(rootTfType, map[string]tftypes.Value{"config": configRaw})

	schema := resourceschema.Schema{
		Attributes: map[string]resourceschema.Attribute{
			"config": resourceschema.SingleNestedAttribute{
				Optional: true,
				Attributes: map[string]resourceschema.Attribute{
					"intelligent_compute_config": resourceschema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]resourceschema.Attribute{
							"additional_regions": resourceschema.ListNestedAttribute{
								Optional: true,
								NestedObject: resourceschema.NestedAttributeObject{
									Attributes: map[string]resourceschema.Attribute{
										"region": resourceschema.StringAttribute{Optional: true},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	configValue := types.ObjectValueMust(
		map[string]attr.Type{"intelligent_compute_config": types.ObjectType{AttrTypes: schedAttrTypes}},
		map[string]attr.Value{"intelligent_compute_config": schedValue},
	)

	return validator.ObjectRequest{
		Path:        path.Root("config"),
		ConfigValue: configValue,
		Config:      tfsdk.Config{Schema: schema, Raw: rootRaw},
	}
}

func TestAdditionalRegionsAwsOnlyValidator(t *testing.T) {
	tests := []struct {
		name            string
		schedConfigNull bool
		state           regionsState
		expectError     bool
	}{
		{name: "no intelligent_compute_config passes", schedConfigNull: true},
		{name: "unset additional_regions passes", state: regionsNull},
		{name: "unknown additional_regions passes", state: regionsUnknown},
		{name: "empty additional_regions passes", state: regionsEmpty},
		{name: "configured additional_regions is rejected", state: regionsSet, expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := makeAdditionalRegionsRequest(t, tt.schedConfigNull, tt.state)
			resp := &validator.ObjectResponse{}

			AdditionalRegionsAwsOnlyValidator().ValidateObject(context.Background(), req, resp)

			if tt.expectError != resp.Diagnostics.HasError() {
				t.Fatalf("expectError=%v, got diagnostics: %v", tt.expectError, resp.Diagnostics)
			}
			if !tt.expectError {
				return
			}
			if got := resp.Diagnostics.Errors()[0].Summary(); got != "Unsupported additional_regions" {
				t.Errorf("unexpected summary: %q", got)
			}
			if detail := resp.Diagnostics.Errors()[0].Detail(); !strings.Contains(detail, "AWS Cloud") {
				t.Errorf("detail should point at AWS Cloud, got: %q", detail)
			}
		})
	}
}
