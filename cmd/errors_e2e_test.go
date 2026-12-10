package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// newErrorAPI starts a fake API that issues tokens and answers GET
// /fabric/v4/ipBlocks/{uuid} with the given status and raw body.
func newErrorAPI(t *testing.T, status int, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && r.URL.Path == "/oauth2/v1/token" {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"access_token":  "fake-token",
				"token_timeout": "3600",
				"token_type":    "Bearer",
				"user_name":     "fake-user",
			})
			return
		}
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/fabric/v4/ipBlocks/") {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	orig := http.DefaultTransport
	http.DefaultTransport = redirectTransport{target: target, base: orig}
	t.Cleanup(func() { http.DefaultTransport = orig })
}

func getIPBlock(t *testing.T) error {
	t.Helper()
	_, err := runCLI(t, "fabricv4", "ip-blocks", "get-ip-block", "--uuid", "11111111-2222-3333-4444-555555555555")
	if err == nil {
		t.Fatal("expected an error")
	}
	return err
}

// A status the SDK doesn't decode (409) used to show only "409 Conflict".
func TestE2E_ErrorBodyShownForUndecodedStatus(t *testing.T) {
	newErrorAPI(t, http.StatusConflict, `[{"errorCode":"EQ-TEST","errorMessage":"the block is already being changed"}]`)

	msg := getIPBlock(t).Error()
	if !strings.Contains(msg, "the block is already being changed") {
		t.Errorf("expected the API's error body in the message, got: %s", msg)
	}
	if strings.Contains(msg, "409 409") {
		t.Errorf("expected the status once, got: %s", msg)
	}
}

// An error body the SDK can't decode used to be replaced by canned text.
func TestE2E_ErrorBodyKeptWhenSDKCannotDecodeIt(t *testing.T) {
	newErrorAPI(t, http.StatusForbidden, `{"message":"user is not a member of project p1"}`)

	msg := getIPBlock(t).Error()
	if !strings.Contains(msg, "user is not a member of project p1") {
		t.Errorf("expected the API's error body in the message, got: %s", msg)
	}
}

// The --request hint is for a body the SDK found missing before sending
// anything, not for an error the server returned.
func TestE2E_RequestHintOnlyForClientSideErrors(t *testing.T) {
	newErrorAPI(t, http.StatusForbidden, `[{"errorCode":"EQ-TEST","errorMessage":"projectId is required and must be specified"}]`)

	msg := getIPBlock(t).Error()
	if strings.Contains(msg, "Hint: This command requires additional fields") {
		t.Errorf("expected no --request hint for a server error, got: %s", msg)
	}
	if !strings.Contains(msg, "projectId is required and must be specified") {
		t.Errorf("expected the server's message, got: %s", msg)
	}
}
