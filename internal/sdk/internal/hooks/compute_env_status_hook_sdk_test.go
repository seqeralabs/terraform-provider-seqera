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
// compute environment status and disposalFailedMessage.
func newDeleteStub(status string) *httptest.Server {
	return newDeleteStubWithMessage(status, disposalFailedMessage)
}

// newDeleteStubWithMessage answers the DELETE with 204 and every describe with
// the given compute environment status and message.
func newDeleteStubWithMessage(status, message string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"computeEnv":{"id":"ce1","status":"` + status + `","message":"` + message + `"}}`))
	}))
}

func newStubClient(url string) *sdk.Seqera {
	return sdk.New(sdk.WithServerURL(url), sdk.WithSecurity(shared.Security{BearerAuth: sdk.Pointer("token")}))
}

// deleteCE runs one of the SDK's compute environment deletes.
type deleteCE func(ctx context.Context, c *sdk.Seqera) error

// failFastDeletes calls every delete in failFastDeleteOperations through the
// SDK. A renamed operation then fails to compile here, or fails the fail-fast
// test, instead of silently falling back to the 15-minute timeout.
var failFastDeletes = map[string]deleteCE{
	"DeleteAWSBatchCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteAWSBatchCE(ctx, operations.DeleteAWSBatchCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteAwsCloudCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteAwsCloudCE(ctx, operations.DeleteAwsCloudCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteAzureBatchCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteAzureBatchCE(ctx, operations.DeleteAzureBatchCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteAzureCloudCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteAzureCloudCE(ctx, operations.DeleteAzureCloudCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteGCPBatchCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteGCPBatchCE(ctx, operations.DeleteGCPBatchCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteGCPCloudCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteGCPCloudCE(ctx, operations.DeleteGCPCloudCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteManagedComputeCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteManagedComputeCE(ctx, operations.DeleteManagedComputeCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
	"DeleteSlurmCE": func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteSlurmCE(ctx, operations.DeleteSlurmCERequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	},
}

var (
	deleteGenericCE = func(ctx context.Context, c *sdk.Seqera) error {
		ws := int64(1)
		_, err := c.ComputeEnvs.DeleteComputeEnv(ctx, operations.DeleteComputeEnvRequest{ComputeEnvID: "ce1", WorkspaceID: &ws})
		return err
	}
	deleteAWSComputeEnv = func(ctx context.Context, c *sdk.Seqera) error {
		_, err := c.ComputeEnvs.DeleteAWSComputeEnv(ctx, operations.DeleteAWSComputeEnvRequest{ComputeEnvID: "ce1", WorkspaceID: 1})
		return err
	}
)

// A compute environment whose deletion fails moves to ERRORED and stays there
// until deleted again. Resources whose Read drops a soft-deleted
// compute environment must fail at once with Platform's message instead of
// polling until the timeout.
func TestTypedCEDeleteFailsWhenDeletionFails(t *testing.T) {
	t.Parallel()
	for name, del := range failFastDeletes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := newDeleteStub("ERRORED")
			defer srv.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			err := del(ctx, newStubClient(srv.URL))

			if err == nil {
				t.Fatal("expected the delete to fail")
			}
			for _, want := range []string{"deletion failed, status ERRORED", disposalFailedMessage, "force"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

// seqera_compute_env and the deprecated seqera_aws_compute_env only drop a
// compute environment from state on 404, so the force-delete advice would not
// hold for them: they keep polling until the compute environment is gone or
// the timeout is reached.
func TestCEDeleteKeepsPollingWhenErroredWithoutSoftDeleteRead(t *testing.T) {
	t.Parallel()
	for name, del := range map[string]deleteCE{"DeleteComputeEnv": deleteGenericCE, "DeleteAWSComputeEnv": deleteAWSComputeEnv} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := newDeleteStub("ERRORED")
			defer srv.Close()

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			err := del(ctx, newStubClient(srv.URL))

			if err == nil || !strings.Contains(err.Error(), "timeout waiting for compute environment (last status: ERRORED)") {
				t.Fatalf("expected the delete to keep polling until the context deadline, got: %v", err)
			}
		})
	}
}

// A compute environment invalidated while DELETING, for example because its
// credentials were deleted, is still being disposed of: the delete keeps
// polling instead of failing.
func TestTypedCEDeleteKeepsPollingWhenInvalid(t *testing.T) {
	t.Parallel()
	srv := newDeleteStub("INVALID")
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := failFastDeletes["DeleteAWSBatchCE"](ctx, newStubClient(srv.URL))

	if err == nil || !strings.Contains(err.Error(), "timeout waiting for compute environment (last status: INVALID)") {
		t.Fatalf("expected the delete to keep polling until the context deadline, got: %v", err)
	}
}

// Without a message from Platform the error still says why it stopped.
func TestTypedCEDeleteFailsWithoutPlatformMessage(t *testing.T) {
	t.Parallel()
	srv := newDeleteStubWithMessage("ERRORED", "")
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	err := failFastDeletes["DeleteAWSBatchCE"](ctx, newStubClient(srv.URL))

	if err == nil || !strings.Contains(err.Error(), "status ERRORED: Seqera Platform gave no reason.") {
		t.Fatalf("expected the error to fall back to a placeholder message, got: %v", err)
	}
}
