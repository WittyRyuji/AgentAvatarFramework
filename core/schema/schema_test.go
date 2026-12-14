package schema

import (
	"path/filepath"
	"testing"
)

func TestEventAndJumpActionValidation(t *testing.T) {
	valid := Event{
		AdapterID:   "wittywork",
		SourceLabel: "Witty",
		SessionID:   "sess-1",
		State:       StateAsking,
		Question:    "Allow go test?",
		JumpAction: &JumpAction{
			Type: JumpHTTPCallback,
			URL:  "http://127.0.0.1:49100/v1/ui/focus",
			Body: map[string]any{"sessionId": "sess-1"},
		},
	}
	if issues := valid.Validate(); len(issues) != 0 {
		t.Fatalf("expected valid event, got issues: %+v", issues)
	}
	if got := valid.SessionKey(); got != "wittywork:sess-1" {
		t.Fatalf("unexpected SessionKey: %q", got)
	}

	// Reject SSRF non-loopback http_callback and dangerous file:// URI.
	badSSRF := valid
	badSSRF.JumpAction = &JumpAction{Type: JumpHTTPCallback, URL: "http://evil.example.com:80/hook"}
	if issues := badSSRF.Validate(); len(issues) == 0 {
		t.Fatal("expected SSRF http_callback to fail validation")
	}

	badFileURI := valid
	badFileURI.JumpAction = &JumpAction{Type: JumpURI, URI: "file:///C:/Windows/System32/cmd.exe"}
	if issues := badFileURI.Validate(); len(issues) == 0 {
		t.Fatal("expected file:// URI to fail validation")
	}

	// Custom state with valid backbone fallback must pass.
	customOK := Event{
		AdapterID:     "codex",
		SessionID:     "c-42",
		State:         State("celebrating"),
		FallbackState: StateIdle,
	}
	if issues := customOK.Validate(); len(issues) != 0 {
		t.Fatalf("expected custom state with valid backbone fallback to pass, got %+v", issues)
	}

	// Non-backbone fallback must fail.
	customBad := customOK
	customBad.FallbackState = StateDone
	if issues := customBad.Validate(); len(issues) == 0 {
		t.Fatal("expected non-backbone fallbackState to fail validation")
	}
}

func TestRuntimeDiscoveryAtomicRoundtrip(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "AAF", "runtime.json")
	want := RuntimeDiscovery{
		Addr:       "127.0.0.1:47921",
		Token:      "deadbeef",
		PID:        12345,
		ActivePack: &ActivePackRef{ID: "official.iris", Name: "Iris", Version: "1.0.0"},
	}
	if err := WriteDiscovery(dst, want); err != nil {
		t.Fatalf("WriteDiscovery: %v", err)
	}
	got, err := ReadDiscovery(dst)
	if err != nil {
		t.Fatalf("ReadDiscovery: %v", err)
	}
	if got.ProtocolVersion != ProtocolVersion || got.Addr != want.Addr || got.Token != want.Token || got.ActivePack.ID != "official.iris" {
		t.Fatalf("roundtrip mismatch: got %+v", got)
	}
}
