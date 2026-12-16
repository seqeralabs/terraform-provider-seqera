package hooks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

/*
Organization Wave Retention Hook

In Terraform, leaving `wave_retention_seconds` out of a seqera_orgs configuration
means "keep the Wave data indefinitely". The Platform update endpoint
(PUT /orgs/{orgId}) reads a missing waveRetentionSeconds as "leave the current
value unchanged" and only clears the retention period when it receives 0. The
generated SDK omits the field when the attribute is null, so without this hook
removing the attribute from the configuration would never clear the period.

This hook fills in waveRetentionSeconds = 0 on UpdateOrganization requests that
do not carry a value. The attribute is plain Optional (see overlays/orgs.yaml),
so a null attribute always means "no retention period" and sending 0 is a no-op
when none is set. Create is left alone: omitting the field there already keeps
the data indefinitely, and the Platform rejects 0 on create.

The hook applies to every UpdateOrganization call and assumes every caller
sends the retention period it wants: a request without one clears it. Today
seqera_orgs is the only caller, and it always sends its planned value. A new
resource or data path that calls UpdateOrganization without carrying the
current retention period would silently clear it, so it must either send the
current value or be excluded here.
*/

const orgWaveRetentionOperationID = "UpdateOrganization"

// OrgWaveRetentionHook sends waveRetentionSeconds = 0 (clear) on organization
// updates that leave it unset.
type OrgWaveRetentionHook struct{}

// BeforeRequest implements the beforeRequestHook interface
func (h *OrgWaveRetentionHook) BeforeRequest(hookCtx BeforeRequestContext, req *http.Request) (*http.Request, error) {
	if hookCtx.OperationID != orgWaveRetentionOperationID || req == nil || req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}

	raw, err := io.ReadAll(req.Body)
	_ = req.Body.Close()
	if err != nil {
		return nil, fmt.Errorf("wave retention: reading request body: %w", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		// Not a JSON object: send it as it was.
		return setReplayableBody(req, raw), nil
	}
	if value, ok := fields["waveRetentionSeconds"]; ok && !bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		return setReplayableBody(req, raw), nil
	}

	fields["waveRetentionSeconds"] = json.RawMessage("0")
	body, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("wave retention: encoding request body: %w", err)
	}
	return setReplayableBody(req, body), nil
}

// setReplayableBody sets body as the request body, keeping it replayable for retries.
func setReplayableBody(req *http.Request, body []byte) *http.Request {
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.ContentLength = int64(len(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	return req
}
