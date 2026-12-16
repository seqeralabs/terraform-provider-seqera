package hooks

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func waveRetentionBeforeRequest(t *testing.T, opID, body string) map[string]json.RawMessage {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "https://api.example/orgs/1", bytes.NewBufferString(body))
	out, err := (&OrgWaveRetentionHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: opID}}, req)
	if err != nil {
		t.Fatalf("BeforeRequest: %v", err)
	}
	sent, err := io.ReadAll(out.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if out.ContentLength != int64(len(sent)) {
		t.Errorf("ContentLength = %d, body has %d bytes", out.ContentLength, len(sent))
	}
	assertReplayable(t, out, sent)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(sent, &fields); err != nil {
		t.Fatalf("body %q is not a JSON object: %v", sent, err)
	}
	return fields
}

// assertReplayable checks that a body the hook has read is set back with
// GetBody, so a retry sends the same bytes.
func assertReplayable(t *testing.T, req *http.Request, sent []byte) {
	t.Helper()
	if req.GetBody == nil {
		t.Fatal("GetBody is nil: a retry could not replay the body")
	}
	again, err := req.GetBody()
	if err != nil {
		t.Fatalf("GetBody: %v", err)
	}
	replay, _ := io.ReadAll(again)
	if !bytes.Equal(replay, sent) {
		t.Errorf("GetBody replays %q, sent %q", replay, sent)
	}
}

func TestOrgWaveRetentionHook_MissingValueClears(t *testing.T) {
	fields := waveRetentionBeforeRequest(t, orgWaveRetentionOperationID, `{"name":"acme","fullName":"Acme"}`)
	if got := string(fields["waveRetentionSeconds"]); got != "0" {
		t.Errorf("waveRetentionSeconds = %q, want 0", got)
	}
	if got := string(fields["name"]); got != `"acme"` {
		t.Errorf("name = %q, other fields must be kept", got)
	}
}

func TestOrgWaveRetentionHook_NullValueClears(t *testing.T) {
	fields := waveRetentionBeforeRequest(t, orgWaveRetentionOperationID, `{"name":"acme","waveRetentionSeconds":null}`)
	if got := string(fields["waveRetentionSeconds"]); got != "0" {
		t.Errorf("waveRetentionSeconds = %q, want 0", got)
	}
}

func TestOrgWaveRetentionHook_SetValueKept(t *testing.T) {
	fields := waveRetentionBeforeRequest(t, orgWaveRetentionOperationID, `{"name":"acme","waveRetentionSeconds":604800}`)
	if got := string(fields["waveRetentionSeconds"]); got != "604800" {
		t.Errorf("waveRetentionSeconds = %q, want 604800", got)
	}
}

func TestOrgWaveRetentionHook_OtherOperationsUntouched(t *testing.T) {
	body := `{"organization":{"name":"acme"}}`
	req := httptest.NewRequest(http.MethodPost, "https://api.example/orgs", bytes.NewBufferString(body))
	out, err := (&OrgWaveRetentionHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: "CreateOrganization"}}, req)
	if err != nil {
		t.Fatalf("BeforeRequest: %v", err)
	}
	sent, _ := io.ReadAll(out.Body)
	if string(sent) != body {
		t.Errorf("body = %q, want it unchanged", sent)
	}
}

func TestOrgWaveRetentionHook_NoBody(t *testing.T) {
	for name, body := range map[string]io.ReadCloser{"nil": nil, "http.NoBody": http.NoBody} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "https://api.example/orgs/1", nil)
			req.Body = body
			out, err := (&OrgWaveRetentionHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: orgWaveRetentionOperationID}}, req)
			if err != nil {
				t.Fatalf("BeforeRequest: %v", err)
			}
			if out != req || out.Body != body {
				t.Errorf("request without a body must be passed through unchanged")
			}
		})
	}
}

func TestOrgWaveRetentionHook_NonJSONBodyUntouched(t *testing.T) {
	for name, body := range map[string]string{"not JSON": "name=acme", "JSON array": `[1,2]`, "JSON null": "null"} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "https://api.example/orgs/1", bytes.NewBufferString(body))
			out, err := (&OrgWaveRetentionHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: orgWaveRetentionOperationID}}, req)
			if err != nil {
				t.Fatalf("BeforeRequest: %v", err)
			}
			sent, _ := io.ReadAll(out.Body)
			if string(sent) != body {
				t.Errorf("body = %q, want it unchanged", sent)
			}
			if out.ContentLength != int64(len(body)) {
				t.Errorf("ContentLength = %d, want %d", out.ContentLength, len(body))
			}
			assertReplayable(t, out, sent)
		})
	}
}
