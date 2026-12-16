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
	if out.GetBody != nil {
		again, _ := out.GetBody()
		replay, _ := io.ReadAll(again)
		if !bytes.Equal(replay, sent) {
			t.Errorf("GetBody replays %q, sent %q", replay, sent)
		}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(sent, &fields); err != nil {
		t.Fatalf("body %q is not a JSON object: %v", sent, err)
	}
	return fields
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
	req := httptest.NewRequest(http.MethodPut, "https://api.example/orgs/1", nil)
	req.Body = nil
	out, err := (&OrgWaveRetentionHook{}).BeforeRequest(BeforeRequestContext{HookContext: HookContext{OperationID: orgWaveRetentionOperationID}}, req)
	if err != nil {
		t.Fatalf("BeforeRequest: %v", err)
	}
	if out != req {
		t.Errorf("request without a body must be passed through")
	}
}
