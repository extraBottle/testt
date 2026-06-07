package realtime

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

const (
	defaultBaseURL = "https://api.openai.com"
	defaultModel   = "gpt-realtime"
	defaultVoice   = "marin"
)

type OpenAIConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Voice   string
}

type OpenAIProvider struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	model      string
	voice      string
}

func NewOpenAIProvider(config OpenAIConfig) *OpenAIProvider {
	return NewOpenAIProviderWithClient(config, &http.Client{Timeout: 10 * time.Second})
}

func NewOpenAIProviderWithClient(config OpenAIConfig, client *http.Client) *OpenAIProvider {
	baseURL := strings.TrimRight(strings.TrimSpace(config.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	modelName := strings.TrimSpace(config.Model)
	if modelName == "" {
		modelName = defaultModel
	}
	voice := strings.TrimSpace(config.Voice)
	if voice == "" {
		voice = defaultVoice
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	return &OpenAIProvider{
		apiKey:     strings.TrimSpace(config.APIKey),
		baseURL:    baseURL,
		httpClient: client,
		model:      modelName,
		voice:      voice,
	}
}

func (p *OpenAIProvider) CreateSession(ctx context.Context, input model.RealtimeSessionRequest) (model.RealtimeSessionResponse, error) {
	if p.apiKey == "" {
		return p.localFallback("OPENAI_API_KEY가 설정되지 않아 로컬 intent를 유지합니다."), nil
	}

	payload := clientSecretRequest{
		ExpiresAfter: expiresAfter{
			Anchor:  "created_at",
			Seconds: 600,
		},
		Session: realtimeSessionRequest{
			Type:         "realtime",
			Model:        p.model,
			Instructions: p.instructions(input),
			Audio: realtimeAudio{
				Output: realtimeAudioOutput{Voice: p.voice},
			},
		},
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return model.RealtimeSessionResponse{}, fmt.Errorf("marshal realtime client secret request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/v1/realtime/client_secrets", bytes.NewReader(encoded))
	if err != nil {
		return model.RealtimeSessionResponse{}, fmt.Errorf("create realtime client secret request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+p.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("OpenAI-Safety-Identifier", safetyIdentifier(input.ProfileID))

	response, err := p.httpClient.Do(request)
	if err != nil {
		return model.RealtimeSessionResponse{}, fmt.Errorf("request realtime client secret: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return model.RealtimeSessionResponse{}, fmt.Errorf("realtime client secret returned status %d", response.StatusCode)
	}

	var created clientSecretResponse
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		return model.RealtimeSessionResponse{}, fmt.Errorf("decode realtime client secret response: %w", err)
	}
	if strings.TrimSpace(created.Value) == "" {
		return model.RealtimeSessionResponse{}, fmt.Errorf("realtime client secret response did not include a value")
	}

	sessionModel := created.Session.Model
	if sessionModel == "" {
		sessionModel = p.model
	}

	return model.RealtimeSessionResponse{
		Mode:         "openai_realtime",
		Enabled:      true,
		Model:        sessionModel,
		Voice:        p.voice,
		ClientSecret: created.Value,
		ExpiresAt:    created.ExpiresAt,
		WebRTCURL:    p.baseURL + "/v1/realtime/calls",
	}, nil
}

func (p *OpenAIProvider) localFallback(reason string) model.RealtimeSessionResponse {
	return model.RealtimeSessionResponse{
		Mode:    "local_intent",
		Enabled: false,
		Model:   p.model,
		Voice:   p.voice,
		Reason:  reason,
	}
}

func (p *OpenAIProvider) instructions(input model.RealtimeSessionRequest) string {
	purpose := strings.TrimSpace(input.Purpose)
	if purpose == "" {
		purpose = "voice control"
	}
	return "You are the optional OpenAI Realtime fallback for a webOS home hub. " +
		"Keep responses short, Korean-first, and focused on TV control intents. " +
		"Never call emergency services directly; only help confirm or cancel the in-app mock safety flow. " +
		"Current purpose: " + purpose + "."
}

func safetyIdentifier(profileID string) string {
	trimmed := strings.TrimSpace(profileID)
	if trimmed == "" {
		trimmed = "anonymous"
	}
	sum := sha256.Sum256([]byte(trimmed))
	return "homehub-" + hex.EncodeToString(sum[:])[:24]
}

type clientSecretRequest struct {
	ExpiresAfter expiresAfter           `json:"expires_after"`
	Session      realtimeSessionRequest `json:"session"`
}

type expiresAfter struct {
	Anchor  string `json:"anchor"`
	Seconds int    `json:"seconds"`
}

type realtimeSessionRequest struct {
	Type         string        `json:"type"`
	Model        string        `json:"model"`
	Instructions string        `json:"instructions"`
	Audio        realtimeAudio `json:"audio"`
}

type realtimeAudio struct {
	Output realtimeAudioOutput `json:"output"`
}

type realtimeAudioOutput struct {
	Voice string `json:"voice"`
}

type clientSecretResponse struct {
	Value     string `json:"value"`
	ExpiresAt int64  `json:"expires_at"`
	Session   struct {
		Model string `json:"model"`
	} `json:"session"`
}
