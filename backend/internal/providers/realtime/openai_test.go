package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

func TestOpenAIProviderCreateSessionReturnsLocalFallbackWithoutAPIKey(t *testing.T) {
	provider := NewOpenAIProvider(OpenAIConfig{Model: "gpt-realtime", Voice: "marin"})

	session, err := provider.CreateSession(context.Background(), model.RealtimeSessionRequest{ProfileID: "profile-senior"})
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if session.Enabled || session.Mode != "local_intent" || session.ClientSecret != "" {
		t.Fatalf("expected disabled local fallback, got %+v", session)
	}
	if !strings.Contains(session.Reason, "OPENAI_API_KEY") {
		t.Fatalf("expected API key fallback reason, got %q", session.Reason)
	}
}

func TestOpenAIProviderCreateSessionMintsClientSecret(t *testing.T) {
	var capturedAuth string
	var capturedSafetyID string
	var capturedBody struct {
		ExpiresAfter struct {
			Anchor  string `json:"anchor"`
			Seconds int    `json:"seconds"`
		} `json:"expires_after"`
		Session struct {
			Type         string `json:"type"`
			Model        string `json:"model"`
			Instructions string `json:"instructions"`
			Audio        struct {
				Output struct {
					Voice string `json:"voice"`
				} `json:"output"`
			} `json:"audio"`
		} `json:"session"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/realtime/client_secrets" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		capturedAuth = r.Header.Get("Authorization")
		capturedSafetyID = r.Header.Get("OpenAI-Safety-Identifier")
		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"value":"ek_test_secret","expires_at":1893456000,"session":{"model":"gpt-realtime-2025-08-25"}}`))
	}))
	defer server.Close()

	provider := NewOpenAIProvider(OpenAIConfig{
		APIKey:  "sk-test",
		BaseURL: server.URL,
		Model:   "gpt-realtime",
		Voice:   "marin",
	})

	session, err := provider.CreateSession(context.Background(), model.RealtimeSessionRequest{
		ProfileID: "profile-student",
		Purpose:   "push_to_talk",
	})
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if capturedAuth != "Bearer sk-test" {
		t.Fatalf("expected bearer auth header, got %q", capturedAuth)
	}
	if !strings.HasPrefix(capturedSafetyID, "homehub-") {
		t.Fatalf("expected privacy-preserving safety identifier, got %q", capturedSafetyID)
	}
	if capturedBody.ExpiresAfter.Anchor != "created_at" || capturedBody.ExpiresAfter.Seconds != 600 {
		t.Fatalf("expected 10 minute client secret TTL, got %+v", capturedBody.ExpiresAfter)
	}
	if capturedBody.Session.Type != "realtime" || capturedBody.Session.Model != "gpt-realtime" {
		t.Fatalf("expected realtime session config, got %+v", capturedBody.Session)
	}
	if capturedBody.Session.Audio.Output.Voice != "marin" {
		t.Fatalf("expected configured voice, got %q", capturedBody.Session.Audio.Output.Voice)
	}
	if !strings.Contains(capturedBody.Session.Instructions, "Never call emergency services directly") {
		t.Fatalf("expected safety instruction, got %q", capturedBody.Session.Instructions)
	}
	if !session.Enabled || session.Mode != "openai_realtime" || session.ClientSecret != "ek_test_secret" {
		t.Fatalf("expected enabled OpenAI realtime session, got %+v", session)
	}
	if session.Model != "gpt-realtime-2025-08-25" || session.WebRTCURL != server.URL+"/v1/realtime/calls" {
		t.Fatalf("expected response metadata, got %+v", session)
	}
}
