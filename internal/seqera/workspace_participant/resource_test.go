package workspace_participant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk"
	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk/models/shared"
)

type member struct {
	MemberID int64  `json:"memberId"`
	UserID   *int64 `json:"userId,omitempty"`
	Email    string `json:"email"`
}

// newMembersServer serves GET /orgs/1/members from members, counting the calls.
func newMembersServer(t *testing.T, members []member, status int, calls *int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		if r.URL.Path != "/orgs/1/members" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusOK {
			_ = json.NewEncoder(w).Encode(map[string]any{"members": members, "totalSize": len(members)})
		}
	}))
}

func newTestResource(url string) *Resource {
	return &Resource{client: sdk.New(sdk.WithServerURL(url), sdk.WithSecurity(shared.Security{BearerAuth: sdk.Pointer("test")}))}
}

func TestResolveUserID(t *testing.T) {
	userID := int64(42)
	members := []member{
		{MemberID: 7, UserID: sdk.Pointer(int64(41)), Email: "other@example.com"},
		{MemberID: 8, UserID: &userID, Email: "alice@example.com"},
		{MemberID: 9, Email: "invited@example.com"},
	}

	tests := []struct {
		name      string
		data      ResourceModel
		status    int
		want      types.Int64
		wantCalls int
		wantError bool
	}{
		{
			name:      "resolves the user of the member",
			data:      ResourceModel{OrgID: types.Int64Value(1), MemberID: types.Int64Value(8), Email: types.StringValue("alice@example.com"), UserID: types.Int64Unknown()},
			status:    http.StatusOK,
			want:      types.Int64Value(42),
			wantCalls: 1,
		},
		{
			name:      "keeps a known user_id without calling the API",
			data:      ResourceModel{OrgID: types.Int64Value(1), MemberID: types.Int64Value(8), UserID: types.Int64Value(42)},
			status:    http.StatusOK,
			want:      types.Int64Value(42),
			wantCalls: 0,
		},
		{
			name:      "invited member without a user stays null",
			data:      ResourceModel{OrgID: types.Int64Value(1), MemberID: types.Int64Value(9), UserID: types.Int64Null()},
			status:    http.StatusOK,
			want:      types.Int64Null(),
			wantCalls: 1,
		},
		{
			name:      "member not found stays null",
			data:      ResourceModel{OrgID: types.Int64Value(1), MemberID: types.Int64Value(99), UserID: types.Int64Unknown()},
			status:    http.StatusOK,
			want:      types.Int64Null(),
			wantCalls: 1,
		},
		{
			name:      "no member_id (team) stays null without calling the API",
			data:      ResourceModel{OrgID: types.Int64Value(1), MemberID: types.Int64Null(), UserID: types.Int64Unknown()},
			status:    http.StatusOK,
			want:      types.Int64Null(),
			wantCalls: 0,
		},
		{
			name:      "API error is reported",
			data:      ResourceModel{OrgID: types.Int64Value(1), MemberID: types.Int64Value(8), UserID: types.Int64Unknown()},
			status:    http.StatusForbidden,
			wantCalls: 1,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			srv := newMembersServer(t, members, tt.status, &calls)
			defer srv.Close()

			data := tt.data
			diags := newTestResource(srv.URL).resolveUserID(context.Background(), &data)

			if diags.HasError() != tt.wantError {
				t.Fatalf("wantError=%v, got diagnostics: %v", tt.wantError, diags)
			}
			if calls != tt.wantCalls {
				t.Errorf("got %d API calls, want %d", calls, tt.wantCalls)
			}
			if !tt.wantError && !data.UserID.Equal(tt.want) {
				t.Errorf("user_id = %v, want %v", data.UserID, tt.want)
			}
		})
	}
}
