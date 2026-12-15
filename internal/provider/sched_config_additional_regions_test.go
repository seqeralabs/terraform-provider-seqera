package provider

import (
	"encoding/json"
	"testing"

	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk/models/shared"
)

// The provider drops an empty additionalRegions from requests and Platform
// stores an empty list as null. The overlay transform reads null back as [] so
// a configured `additional_regions = []` does not force a replacement on every
// plan, as with machine_types (#321).
func TestSchedConfigAdditionalRegionsNullReadsAsEmpty(t *testing.T) {
	cases := []struct {
		name      string
		body      string
		wantCount int
	}{
		{name: "null", body: `{"additionalRegions":null}`},
		{name: "absent", body: `{}`},
		{name: "empty", body: `{"additionalRegions":[]}`},
		{name: "listed", body: `{"additionalRegions":[{"region":"eu-west-2"}]}`, wantCount: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var sc shared.SchedConfig
			if err := json.Unmarshal([]byte(tc.body), &sc); err != nil {
				t.Fatal(err)
			}
			if sc.AdditionalRegions == nil {
				t.Fatal("additionalRegions is nil, want a non-nil list")
			}
			if len(sc.AdditionalRegions) != tc.wantCount {
				t.Fatalf("additionalRegions = %+v, want %d entries", sc.AdditionalRegions, tc.wantCount)
			}
		})
	}

	// machineTypes keeps its own transform in the same jq program.
	var sc shared.SchedConfig
	if err := json.Unmarshal([]byte(`{}`), &sc); err != nil {
		t.Fatal(err)
	}
	if sc.MachineTypes == nil {
		t.Fatal("machineTypes is nil, want []")
	}
}
