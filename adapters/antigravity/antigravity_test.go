package antigravity

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestAntigravityHookAndLSTitleResolution(t *testing.T) {
	ls := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/product.v1.ConversationService/GetConversation" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("x-antigravity-csrf-token") != "csrf-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"annotations": map[string]any{"title": "AAF Phase 3 Adapters"},
		})
	}))
	defer ls.Close()

	lsAddr := strings.TrimPrefix(ls.URL, "http://")

	ev, ok := ParseHookWithEnv("PreToolUse", []byte(`{
		"conversation_id": "conv-abc",
		"tool_name": "ask_question",
		"tool_input": {"questions": [{"question": "允许推送吗？", "options": ["确认", "取消"]}]}
	}`), lsAddr, "csrf-secret")
	if !ok {
		t.Fatalf("expected valid asking event")
	}
	if ev.AdapterID != "antigravity" || ev.SourceLabel != "AG" || ev.State != schema.StateAsking {
		t.Fatalf("unexpected event: %+v", ev)
	}
	if ev.Title != "AAF Phase 3 Adapters" {
		t.Fatalf("expected LS-resolved title, got %q", ev.Title)
	}
	if ev.Question != "允许推送吗？" || len(ev.Options) != 2 {
		t.Fatalf("unexpected question/options: %q %v", ev.Question, ev.Options)
	}
	if ev.JumpAction == nil || ev.JumpAction.Palette == nil || ev.JumpAction.Palette.Shortcut != "Ctrl+K" {
		t.Fatalf("expected Ctrl+K PaletteJump, got %+v", ev.JumpAction)
	}

	written, err := WritePluginBundle(t.TempDir(), `C:\AAF\aaf.exe`)
	if err != nil || len(written) != 3 {
		t.Fatalf("WritePluginBundle failed: err=%v files=%v", err, written)
	}
}
