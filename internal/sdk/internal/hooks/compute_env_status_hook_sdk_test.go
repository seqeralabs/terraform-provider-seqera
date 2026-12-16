package hooks_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk"
	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk/models/operations"
	"github.com/seqeralabs/terraform-provider-seqera/internal/sdk/models/shared"
)

const disposalFailedMessage = "Failed to dispose compute environment resources. Access denied"

// newDeleteStub answers the DELETE with 204 and every describe with the given
// compute environment status and message.
func newDeleteStub(status string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"computeEnv":{"id":"ce1","status":"` + status + `","message":"` + disposalFailedMessage + `"}}`))
	}))
}

func newStubClient(url string) *sdk.Seqera {
	return sdk.New(sdk.WithServerURL(url), sdk.WithSecurity(shared.Security{BearerAuth: sdk.Pointer("token")}))
}

// A typed compute environment whose deletion fails moves to ERRORED or INVALID
// and stays there: Platform then only force-deletes it. The delete must fail
// at once with the Platform's message instead of polling until the timeout.
func TestTypedCEDeleteFailsWhenDeletionFails(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"ERRORED", "INVALID"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			srv := newDeleteStub(status)
			defer srv.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_, err := newStubClient(srv.URL).ComputeEnvs.DeleteAWSBatchCE(ctx, operations.DeleteAWSBatchCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})

			if err == nil {
				t.Fatal("expected the delete to fail")
			}
			for _, want := range []string{status, disposalFailedMessage, "force"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

// The generic seqera_compute_env resource keeps its current behaviour: it
// polls on until the compute environment is gone or the timeout is reached.
func TestGenericCEDeleteKeepsPollingWhenErrored(t *testing.T) {
	t.Parallel()
	srv := newDeleteStub("ERRORED")
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ws := int64(1)
	_, err := newStubClient(srv.URL).ComputeEnvs.DeleteComputeEnv(ctx, operations.DeleteComputeEnvRequest{ComputeEnvID: "ce1", WorkspaceID: &ws})

	if err == nil || strings.Contains(err.Error(), disposalFailedMessage) {
		t.Fatalf("expected the generic delete to keep polling until the context deadline, got: %v", err)
	}
}
