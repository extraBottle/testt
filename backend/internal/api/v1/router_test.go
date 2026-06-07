package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/repository"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/service"
)

func TestHealthReturnsOK(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/health")
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var body responseEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !body.Success {
		t.Fatalf("expected success response")
	}
}

func TestHomeReturnsDefaultProfileLayout(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/profiles/me/home")
	if err != nil {
		t.Fatalf("GET /profiles/me/home failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Profile struct {
				ID string `json:"id"`
			} `json:"profile"`
			Apps []struct {
				ID string `json:"id"`
			} `json:"apps"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !body.Success {
		t.Fatalf("expected success response")
	}
	if body.Data.Profile.ID != defaultProfileID {
		t.Fatalf("expected default profile %q, got %q", defaultProfileID, body.Data.Profile.ID)
	}
	if len(body.Data.Apps) == 0 {
		t.Fatalf("expected seeded apps")
	}
}

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	homeService := service.NewHomeService(repository.NewMemoryRepository())
	server := httptest.NewServer(NewRouter(
		homeService,
		RouterConfig{AllowedOrigins: []string{"http://localhost:3002"}},
	))
	defer server.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/health", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Origin", "http://localhost:3002")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3002" {
		t.Fatalf("expected configured CORS origin, got %q", got)
	}
}

func TestLoginReturnsDemoToken(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp := requestJSON(t, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"profileId": "profile-senior",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	data := decodeData[struct {
		Token   string `json:"token"`
		Profile struct {
			ID string `json:"id"`
		} `json:"profile"`
	}](t, resp)
	if data.Token == "" || data.Profile.ID != "profile-senior" {
		t.Fatalf("expected senior login response, got %+v", data)
	}
}

func TestAppsCanBeReorderedAndLaunched(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/apps")
	if err != nil {
		t.Fatalf("GET /apps failed: %v", err)
	}
	defer resp.Body.Close()

	appList := decodeData[struct {
		Apps []struct {
			ID       string `json:"id"`
			Position int    `json:"position"`
		} `json:"apps"`
	}](t, resp)
	if len(appList.Apps) < 2 {
		t.Fatalf("expected seeded apps, got %d", len(appList.Apps))
	}

	reorderedIDs := make([]string, 0, len(appList.Apps))
	for index := len(appList.Apps) - 1; index >= 0; index-- {
		reorderedIDs = append(reorderedIDs, appList.Apps[index].ID)
	}
	resp = requestJSON(t, http.MethodPatch, server.URL+"/api/v1/profiles/me/apps/order", map[string][]string{
		"appIds": reorderedIDs,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	ordered := decodeData[struct {
		Apps []struct {
			ID       string `json:"id"`
			Position int    `json:"position"`
		} `json:"apps"`
	}](t, resp)
	if ordered.Apps[0].ID != reorderedIDs[0] || ordered.Apps[0].Position != 0 {
		t.Fatalf("expected reordered first app, got %+v", ordered.Apps[0])
	}

	resp = requestJSON(t, http.MethodPost, server.URL+"/api/v1/apps/"+ordered.Apps[0].ID+"/launch", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	launch := decodeData[struct {
		AppID  string `json:"appId"`
		Status string `json:"status"`
	}](t, resp)
	if launch.AppID != ordered.Apps[0].ID || launch.Status != "launched_mock" {
		t.Fatalf("expected mock app launch, got %+v", launch)
	}
}

func TestDevicesEventsCanBeCreatedAndRead(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/devices")
	if err != nil {
		t.Fatalf("GET /devices failed: %v", err)
	}
	defer resp.Body.Close()
	devices := decodeData[struct {
		Devices []struct {
			ID string `json:"id"`
		} `json:"devices"`
	}](t, resp)
	if len(devices.Devices) == 0 {
		t.Fatalf("expected seeded devices")
	}

	resp = requestJSON(t, http.MethodPost, server.URL+"/api/v1/devices/events", map[string]string{
		"deviceId": devices.Devices[0].ID,
		"severity": "critical",
		"message":  "긴급 점검이 필요합니다.",
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	event := decodeData[struct {
		ID   string `json:"id"`
		Read bool   `json:"read"`
	}](t, resp)
	if event.ID == "" || event.Read {
		t.Fatalf("expected unread created event, got %+v", event)
	}

	resp = requestJSON(t, http.MethodPatch, server.URL+"/api/v1/devices/events/"+event.ID+"/read", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	readEvent := decodeData[struct {
		ID   string `json:"id"`
		Read bool   `json:"read"`
	}](t, resp)
	if readEvent.ID != event.ID || !readEvent.Read {
		t.Fatalf("expected read event, got %+v", readEvent)
	}
}

func TestVoiceRoutineAndCardsEndpointsReturnDemoContracts(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp := requestJSON(t, http.MethodPost, server.URL+"/api/v1/voice/commands", map[string]string{
		"transcript": "영화 모드 실행",
	})
	defer resp.Body.Close()
	voice := decodeData[struct {
		Intent string            `json:"intent"`
		Slots  map[string]string `json:"slots"`
	}](t, resp)
	if voice.Intent != "run_routine" || voice.Slots["routineId"] != "routine-movie" {
		t.Fatalf("expected movie routine intent, got %+v", voice)
	}

	resp, err := http.Get(server.URL + "/api/v1/home/cards")
	if err != nil {
		t.Fatalf("GET /home/cards failed: %v", err)
	}
	defer resp.Body.Close()
	cards := decodeData[struct {
		Cards []struct {
			ID string `json:"id"`
		} `json:"cards"`
	}](t, resp)
	if len(cards.Cards) == 0 {
		t.Fatalf("expected home cards")
	}

	resp, err = http.Get(server.URL + "/api/v1/routines")
	if err != nil {
		t.Fatalf("GET /routines failed: %v", err)
	}
	defer resp.Body.Close()
	routines := decodeData[struct {
		Routines []struct {
			ID string `json:"id"`
		} `json:"routines"`
	}](t, resp)
	if len(routines.Routines) == 0 {
		t.Fatalf("expected seeded routines")
	}

	resp = requestJSON(t, http.MethodPost, server.URL+"/api/v1/routines/routine-movie/run", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	run := decodeData[struct {
		RoutineID string `json:"routineId"`
		Status    string `json:"status"`
	}](t, resp)
	if run.RoutineID != "routine-movie" || run.Status != "completed_mock" {
		t.Fatalf("expected completed mock routine, got %+v", run)
	}
}

func TestSeniorCheckinAndEmergencyEventCanBeRespondedAndCancelled(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/senior/checkins?profileId=profile-senior")
	if err != nil {
		t.Fatalf("GET /senior/checkins failed: %v", err)
	}
	defer resp.Body.Close()
	checkins := decodeData[struct {
		Checkins []struct {
			ID string `json:"id"`
		} `json:"checkins"`
	}](t, resp)
	if len(checkins.Checkins) == 0 {
		t.Fatalf("expected senior checkins")
	}

	resp = requestJSON(t, http.MethodPost, server.URL+"/api/v1/senior/checkins/"+checkins.Checkins[0].ID+"/respond?profileId=profile-senior", map[string]string{
		"status": "confirmed",
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	checkin := decodeData[struct {
		Status string `json:"status"`
	}](t, resp)
	if checkin.Status != "confirmed" {
		t.Fatalf("expected confirmed checkin, got %+v", checkin)
	}

	resp = requestJSON(t, http.MethodPost, server.URL+"/api/v1/emergency/events", map[string]string{
		"profileId": "profile-senior",
		"phrase":    "119 불러줘",
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	event := decodeData[struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}](t, resp)
	if event.ID == "" || event.Status != "pending" {
		t.Fatalf("expected pending emergency event, got %+v", event)
	}

	resp = requestJSON(t, http.MethodPost, server.URL+"/api/v1/emergency/events/"+event.ID+"/cancel", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	cancelled := decodeData[struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}](t, resp)
	if cancelled.ID != event.ID || cancelled.Status != "cancelled" {
		t.Fatalf("expected cancelled emergency event, got %+v", cancelled)
	}
}

func TestRecommendationAndAdsReturnMockSlots(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/recommendations")
	if err != nil {
		t.Fatalf("GET /recommendations failed: %v", err)
	}
	defer resp.Body.Close()
	recommendations := decodeData[struct {
		Recommendations []struct {
			ID string `json:"id"`
		} `json:"recommendations"`
	}](t, resp)
	if len(recommendations.Recommendations) == 0 {
		t.Fatalf("expected recommendations")
	}

	resp, err = http.Get(server.URL + "/api/v1/ads/home")
	if err != nil {
		t.Fatalf("GET /ads/home failed: %v", err)
	}
	defer resp.Body.Close()
	ads := decodeData[struct {
		Ads []struct {
			MockOnly bool `json:"mockOnly"`
		} `json:"ads"`
	}](t, resp)
	if len(ads.Ads) == 0 || !ads.Ads[0].MockOnly {
		t.Fatalf("expected mock ad slots, got %+v", ads.Ads)
	}
}

func TestGuardianNotificationMockReturnsSentStatus(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp := requestJSON(t, http.MethodPost, server.URL+"/api/v1/notifications/guardian/mock", map[string]string{
		"profileId":        "profile-senior",
		"emergencyEventId": "emergency-001",
		"message":          "응급 이벤트 확인이 필요합니다.",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	notification := decodeData[struct {
		ProfileID string `json:"profileId"`
		Status    string `json:"status"`
		Target    string `json:"target"`
	}](t, resp)
	if notification.ProfileID != "profile-senior" || notification.Status != "guardian_notified_mock" || notification.Target != "guardian_mock" {
		t.Fatalf("expected guardian mock notification, got %+v", notification)
	}
}

func TestRealtimeSessionReturnsLocalFallbackWhenProviderMissing(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	resp := requestJSON(t, http.MethodPost, server.URL+"/api/v1/voice/realtime/session", map[string]string{
		"profileId": "profile-student",
		"purpose":   "push_to_talk",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	session := decodeData[struct {
		Mode         string `json:"mode"`
		Enabled      bool   `json:"enabled"`
		ClientSecret string `json:"clientSecret"`
		Reason       string `json:"reason"`
	}](t, resp)
	if session.Mode != "local_intent" || session.Enabled || session.ClientSecret != "" || session.Reason == "" {
		t.Fatalf("expected safe local fallback, got %+v", session)
	}
}

func TestRealtimeSessionUsesConfiguredProvider(t *testing.T) {
	provider := &fakeRealtimeProvider{
		session: model.RealtimeSessionResponse{
			Mode:         "openai_realtime",
			Enabled:      true,
			Model:        "gpt-realtime",
			Voice:        "marin",
			ClientSecret: "ek_test",
			ExpiresAt:    1893456000,
			WebRTCURL:    "https://api.openai.com/v1/realtime/calls",
		},
	}
	homeService := service.NewHomeService(repository.NewMemoryRepository())
	server := httptest.NewServer(NewRouter(homeService, RouterConfig{Realtime: provider}))
	defer server.Close()

	resp := requestJSON(t, http.MethodPost, server.URL+"/api/v1/voice/realtime/session", map[string]string{
		"profileId": "profile-senior",
		"purpose":   "emergency_confirmation",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	session := decodeData[struct {
		Mode         string `json:"mode"`
		Enabled      bool   `json:"enabled"`
		ClientSecret string `json:"clientSecret"`
	}](t, resp)
	if !session.Enabled || session.Mode != "openai_realtime" || session.ClientSecret != "ek_test" {
		t.Fatalf("expected realtime session, got %+v", session)
	}
	if provider.input.ProfileID != "profile-senior" || provider.input.Purpose != "emergency_confirmation" {
		t.Fatalf("expected provider input to be passed through, got %+v", provider.input)
	}
}

func newTestServer() *httptest.Server {
	homeService := service.NewHomeService(repository.NewMemoryRepository())
	return httptest.NewServer(NewRouter(homeService))
}

func newTestServerWithProfiles(t *testing.T) *httptest.Server {
	t.Helper()

	repo := repository.NewMemoryRepository()
	profileStore, err := service.NewProfileStore(t.TempDir(), repo.Profiles())
	if err != nil {
		t.Fatalf("new profile store: %v", err)
	}
	homeService := service.NewHomeServiceWithProfiles(repo, profileStore)
	return httptest.NewServer(NewRouter(homeService))
}

func TestCreatedProfileSupportsMutationFlows(t *testing.T) {
	server := newTestServerWithProfiles(t)
	defer server.Close()

	created := decodeData[struct {
		ID   string `json:"id"`
		Mode string `json:"mode"`
	}](t, mustRequest(t, http.MethodPost, server.URL+"/api/v1/profiles", map[string]interface{}{
		"name":           "리그레션손님",
		"mode":           "guest",
		"pin":            "1234",
		"preferenceTags": []string{"demo"},
	}))
	if created.ID == "" {
		t.Fatalf("expected new profile id, got %+v", created)
	}

	appsResp := decodeData[struct {
		Apps []struct {
			ID string `json:"id"`
		} `json:"apps"`
	}](t, mustGet(t, server.URL+"/api/v1/apps?profileId="+created.ID))
	if len(appsResp.Apps) == 0 {
		t.Fatalf("expected cloned apps for new profile")
	}

	reordered := make([]string, 0, len(appsResp.Apps))
	for index := len(appsResp.Apps) - 1; index >= 0; index-- {
		reordered = append(reordered, appsResp.Apps[index].ID)
	}
	resp := mustRequest(t, http.MethodPatch,
		server.URL+"/api/v1/profiles/me/apps/order?profileId="+created.ID,
		map[string][]string{"appIds": reordered})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("REG-1 apps/order: expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = mustRequest(t, http.MethodPost,
		server.URL+"/api/v1/apps/"+reordered[0]+"/launch?profileId="+created.ID, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("REG-2 app launch: expected 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = mustRequest(t, http.MethodPost,
		server.URL+"/api/v1/routines/routine-movie/run?profileId="+created.ID, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("REG-3 routine run: expected 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = mustRequest(t, http.MethodPost, server.URL+"/api/v1/emergency/events", map[string]string{
		"profileId": created.ID,
		"phrase":    "119 불러줘",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("REG-4 emergency event: expected 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestGuardianNotificationUsesCreatedProfileName(t *testing.T) {
	server := newTestServerWithProfiles(t)
	defer server.Close()

	created := decodeData[struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}](t, mustRequest(t, http.MethodPost, server.URL+"/api/v1/profiles", map[string]interface{}{
		"name":           "회귀게스트",
		"mode":           "guest",
		"pin":            "1234",
		"preferenceTags": []string{"demo"},
	}))
	if created.ID == "" || created.Name != "회귀게스트" {
		t.Fatalf("expected created profile, got %+v", created)
	}

	// Empty message → server fills default body. Must use the real profile name,
	// not the guest seed template name ("손님").
	notification := decodeData[struct {
		ProfileID string `json:"profileId"`
		Message   string `json:"message"`
	}](t, mustRequest(t, http.MethodPost, server.URL+"/api/v1/notifications/guardian/mock", map[string]string{
		"profileId":        created.ID,
		"emergencyEventId": "emergency-test",
		"message":          "",
	}))

	if notification.ProfileID != created.ID {
		t.Fatalf("expected notification for %q, got %q", created.ID, notification.ProfileID)
	}
	if !strings.Contains(notification.Message, "회귀게스트") {
		t.Fatalf("expected default message to contain created profile name %q, got %q",
			"회귀게스트", notification.Message)
	}
	if strings.Contains(notification.Message, "손님") {
		t.Fatalf("default message leaked guest template name %q in %q",
			"손님", notification.Message)
	}
}

func TestCreatedSeniorProfileCanRespondToCheckin(t *testing.T) {
	server := newTestServerWithProfiles(t)
	defer server.Close()

	created := decodeData[struct {
		ID string `json:"id"`
	}](t, mustRequest(t, http.MethodPost, server.URL+"/api/v1/profiles", map[string]interface{}{
		"name":           "리그레션어르신",
		"mode":           "senior",
		"pin":            "1234",
		"preferenceTags": []string{"care"},
	}))
	if created.ID == "" {
		t.Fatalf("expected new senior profile")
	}

	checkins := decodeData[struct {
		Checkins []struct {
			ID string `json:"id"`
		} `json:"checkins"`
	}](t, mustGet(t, server.URL+"/api/v1/senior/checkins?profileId="+created.ID))
	if len(checkins.Checkins) == 0 {
		t.Fatalf("REG-5 expected senior_checkins to be cloned for senior profile")
	}

	resp := mustRequest(t, http.MethodPost,
		server.URL+"/api/v1/senior/checkins/"+checkins.Checkins[0].ID+"/respond?profileId="+created.ID,
		map[string]string{"status": "confirmed"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("REG-5 senior respond: expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func mustRequest(t *testing.T, method string, url string, body interface{}) *http.Response {
	t.Helper()
	resp := requestJSON(t, method, url, body)
	return resp
}

func mustGet(t *testing.T, url string) *http.Response {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	return resp
}

type fakeRealtimeProvider struct {
	input   model.RealtimeSessionRequest
	session model.RealtimeSessionResponse
}

func (p *fakeRealtimeProvider) CreateSession(ctx context.Context, input model.RealtimeSessionRequest) (model.RealtimeSessionResponse, error) {
	p.input = input
	return p.session, nil
}

func requestJSON(t *testing.T, method string, url string, body interface{}) *http.Response {
	t.Helper()

	var payload *bytes.Reader
	if body == nil {
		payload = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		payload = bytes.NewReader(encoded)
	}

	req, err := http.NewRequest(method, url, payload)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, url, err)
	}
	return resp
}

func decodeData[T any](t *testing.T, resp *http.Response) T {
	t.Helper()

	var envelope struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Error   *apiError       `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response envelope: %v", err)
	}
	if !envelope.Success {
		t.Fatalf("expected success response, got error %+v", envelope.Error)
	}

	var data T
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		t.Fatalf("decode response data: %v", err)
	}
	return data
}
