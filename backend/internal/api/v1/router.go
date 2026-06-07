package v1

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

const defaultProfileID = "profile-student"

type repositoryReader interface {
	Profiles() []model.Profile
	Home(profileID string) (model.HomeResponse, bool)
	Login(profileID string) (model.LoginResponse, bool)
	AuthenticateProfile(profileID string, pin string, faceDescriptor string) (model.LoginResponse, bool)
	LoginByFace(faceDescriptor string) (model.LoginResponse, bool)
	CreateProfile(input model.ProfileRequest) (model.Profile, error)
	UpdateProfile(profileID string, input model.ProfileRequest) (model.Profile, error)
	Apps(profileID string) ([]model.App, bool)
	UpdateAppOrder(profileID string, appIDs []string) ([]model.App, bool)
	LaunchApp(profileID string, appID string) (model.AppLaunch, bool)
	Cards(profileID string) ([]model.HomeCard, bool)
	Devices() []model.Device
	DeviceEvents() []model.DeviceEvent
	CreateDeviceEvent(input model.CreateDeviceEventRequest) (model.DeviceEvent, bool)
	MarkDeviceEventRead(eventID string) (model.DeviceEvent, bool)
	Recommendations(profileID string) ([]model.Recommendation, bool)
	Ads(profileID string) ([]model.HomeAd, bool)
	Routines(profileID string) ([]model.Routine, bool)
	RunRoutine(profileID string, routineID string) (model.RoutineRun, bool)
	ParseVoiceCommand(input model.VoiceCommandRequest) model.VoiceCommandResponse
	SeniorCheckins(profileID string) ([]model.SeniorCheckin, bool)
	RespondSeniorCheckin(profileID string, checkinID string, status string) (model.SeniorCheckin, bool)
	CreateEmergencyEvent(input model.EmergencyEventRequest) (model.EmergencyEvent, bool)
	CancelEmergencyEvent(eventID string) (model.EmergencyEvent, bool)
	SendGuardianNotification(input model.GuardianNotificationRequest) (model.GuardianNotification, bool)
}

type realtimeSessionCreator interface {
	CreateSession(ctx context.Context, input model.RealtimeSessionRequest) (model.RealtimeSessionResponse, error)
}

type RouterConfig struct {
	AllowedOrigins []string
	Realtime       realtimeSessionCreator
}

func NewRouter(repo repositoryReader, config ...RouterConfig) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", healthHandler)
	mux.HandleFunc("GET /api/v1/version", versionHandler)
	mux.HandleFunc("POST /api/v1/auth/login", loginHandler(repo))
	mux.HandleFunc("POST /api/v1/auth/face-login", faceLoginHandler(repo))
	mux.HandleFunc("GET /api/v1/profiles", profilesHandler(repo))
	mux.HandleFunc("POST /api/v1/profiles", createProfileHandler(repo))
	mux.HandleFunc("PATCH /api/v1/profiles/{profile_id}", updateProfileHandler(repo))
	mux.HandleFunc("GET /api/v1/profiles/me/home", homeHandler(repo))
	mux.HandleFunc("GET /api/v1/apps", appsHandler(repo))
	mux.HandleFunc("PATCH /api/v1/profiles/me/apps/order", appOrderHandler(repo))
	mux.HandleFunc("POST /api/v1/apps/{app_id}/launch", appLaunchHandler(repo))
	mux.HandleFunc("GET /api/v1/home/cards", cardsHandler(repo))
	mux.HandleFunc("GET /api/v1/devices", devicesHandler(repo))
	mux.HandleFunc("GET /api/v1/devices/events", deviceEventsHandler(repo))
	mux.HandleFunc("POST /api/v1/devices/events", createDeviceEventHandler(repo))
	mux.HandleFunc("PATCH /api/v1/devices/events/{event_id}/read", markDeviceEventReadHandler(repo))
	mux.HandleFunc("GET /api/v1/recommendations", recommendationsHandler(repo))
	mux.HandleFunc("GET /api/v1/ads/home", adsHandler(repo))
	mux.HandleFunc("GET /api/v1/routines", routinesHandler(repo))
	mux.HandleFunc("POST /api/v1/routines/{routine_id}/run", runRoutineHandler(repo))
	mux.HandleFunc("POST /api/v1/voice/commands", voiceCommandHandler(repo))
	mux.HandleFunc("POST /api/v1/voice/realtime/session", realtimeSessionHandler(realtimeFromConfig(config)))
	mux.HandleFunc("GET /api/v1/senior/checkins", seniorCheckinsHandler(repo))
	mux.HandleFunc("POST /api/v1/senior/checkins/{checkin_id}/respond", respondSeniorCheckinHandler(repo))
	mux.HandleFunc("POST /api/v1/emergency/events", createEmergencyEventHandler(repo))
	mux.HandleFunc("POST /api/v1/emergency/events/{event_id}/cancel", cancelEmergencyEventHandler(repo))
	mux.HandleFunc("POST /api/v1/notifications/guardian/mock", guardianNotificationHandler(repo))

	allowedOrigins := []string{}
	if len(config) > 0 {
		allowedOrigins = config[0].AllowedOrigins
	}
	return withCORS(mux, allowedOrigins)
}

func realtimeFromConfig(config []RouterConfig) realtimeSessionCreator {
	if len(config) == 0 {
		return nil
	}
	return config[0].Realtime
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "ContextAware Voice Home Hub API",
		"version": "0.1.0",
	})
}

func profilesHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"profiles": repo.Profiles(),
		})
	}
}

func loginHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.LoginRequest
		if !decodeBody(w, r, &input) {
			return
		}
		profileID := profileIDOrDefault(input.ProfileID)
		login, ok := repo.AuthenticateProfile(profileID, input.Pin, input.FaceDescriptor)
		if !ok {
			writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid demo profile.")
			return
		}
		writeJSON(w, http.StatusOK, login)
	}
}

func faceLoginHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.FaceLoginRequest
		if !decodeBody(w, r, &input) {
			return
		}
		login, ok := repo.LoginByFace(input.FaceDescriptor)
		if !ok {
			writeError(w, http.StatusUnauthorized, "FACE_NOT_RECOGNIZED", "Face login did not match a registered profile.")
			return
		}
		writeJSON(w, http.StatusOK, login)
	}
}

func createProfileHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.ProfileRequest
		if !decodeBody(w, r, &input) {
			return
		}
		profile, err := repo.CreateProfile(input)
		if err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Profile name, role, and a 4-digit PIN are required.")
			return
		}
		writeJSON(w, http.StatusCreated, profile)
	}
}

func updateProfileHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.ProfileRequest
		if !decodeBody(w, r, &input) {
			return
		}
		profile, err := repo.UpdateProfile(strings.TrimSpace(r.PathValue("profile_id")), input)
		if err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Profile could not be updated.")
			return
		}
		writeJSON(w, http.StatusOK, profile)
	}
}

func homeHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		profileID := profileIDFromQuery(r)

		home, ok := repo.Home(profileID)
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}

		writeJSON(w, http.StatusOK, home)
	}
}

func appsHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apps, ok := repo.Apps(profileIDFromQuery(r))
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"apps": apps})
	}
}

func appOrderHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.AppOrderRequest
		if !decodeBody(w, r, &input) {
			return
		}
		if len(input.AppIDs) == 0 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "appIds must not be empty.")
			return
		}
		apps, ok := repo.UpdateAppOrder(profileIDFromQuery(r), input.AppIDs)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_APP_ORDER", "App order does not match the profile apps.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"apps": apps})
	}
}

func appLaunchHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		launch, ok := repo.LaunchApp(profileIDFromQuery(r), strings.TrimSpace(r.PathValue("app_id")))
		if !ok {
			writeError(w, http.StatusNotFound, "APP_NOT_FOUND", "App not found.")
			return
		}
		writeJSON(w, http.StatusCreated, launch)
	}
}

func cardsHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cards, ok := repo.Cards(profileIDFromQuery(r))
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"cards": cards})
	}
}

func devicesHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{"devices": repo.Devices()})
	}
}

func deviceEventsHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{"events": repo.DeviceEvents()})
	}
}

func createDeviceEventHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.CreateDeviceEventRequest
		if !decodeBody(w, r, &input) {
			return
		}
		input.DeviceID = strings.TrimSpace(input.DeviceID)
		input.Severity = strings.TrimSpace(input.Severity)
		input.Message = strings.TrimSpace(input.Message)
		if input.DeviceID == "" || input.Severity == "" || input.Message == "" {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "deviceId, severity, and message are required.")
			return
		}
		event, ok := repo.CreateDeviceEvent(input)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_DEVICE_EVENT", "Device event is invalid.")
			return
		}
		writeJSON(w, http.StatusCreated, event)
	}
}

func markDeviceEventReadHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, ok := repo.MarkDeviceEventRead(strings.TrimSpace(r.PathValue("event_id")))
		if !ok {
			writeError(w, http.StatusNotFound, "DEVICE_EVENT_NOT_FOUND", "Device event not found.")
			return
		}
		writeJSON(w, http.StatusOK, event)
	}
}

func recommendationsHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		recommendations, ok := repo.Recommendations(profileIDFromQuery(r))
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"recommendations": recommendations})
	}
}

func adsHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ads, ok := repo.Ads(profileIDFromQuery(r))
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ads": ads})
	}
}

func routinesHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		routines, ok := repo.Routines(profileIDFromQuery(r))
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"routines": routines})
	}
}

func runRoutineHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		run, ok := repo.RunRoutine(profileIDFromQuery(r), strings.TrimSpace(r.PathValue("routine_id")))
		if !ok {
			writeError(w, http.StatusNotFound, "ROUTINE_NOT_FOUND", "Routine not found.")
			return
		}
		writeJSON(w, http.StatusCreated, run)
	}
}

func voiceCommandHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.VoiceCommandRequest
		if !decodeBody(w, r, &input) {
			return
		}
		input.Transcript = strings.TrimSpace(input.Transcript)
		if input.Transcript == "" {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "transcript is required.")
			return
		}
		input.ProfileID = profileIDOrDefault(input.ProfileID)
		writeJSON(w, http.StatusOK, repo.ParseVoiceCommand(input))
	}
}

func realtimeSessionHandler(provider realtimeSessionCreator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.RealtimeSessionRequest
		if !decodeBody(w, r, &input) {
			return
		}
		input.ProfileID = profileIDOrDefault(input.ProfileID)
		input.Purpose = strings.TrimSpace(input.Purpose)

		if provider == nil {
			writeJSON(w, http.StatusOK, model.RealtimeSessionResponse{
				Mode:    "local_intent",
				Enabled: false,
				Model:   "gpt-realtime",
				Voice:   "marin",
				Reason:  "Realtime provider가 설정되지 않아 로컬 intent를 유지합니다.",
			})
			return
		}

		session, err := provider.CreateSession(r.Context(), input)
		if err != nil {
			writeError(w, http.StatusBadGateway, "REALTIME_SESSION_UNAVAILABLE", "Realtime fallback session is unavailable.")
			return
		}
		writeJSON(w, http.StatusOK, session)
	}
}

func seniorCheckinsHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		checkins, ok := repo.SeniorCheckins(profileIDFromQuery(r))
		if !ok {
			writeError(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Profile not found.")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"checkins": checkins})
	}
}

func respondSeniorCheckinHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.RespondSeniorCheckinRequest
		if !decodeBody(w, r, &input) {
			return
		}
		status := strings.TrimSpace(input.Status)
		if status == "" {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "status is required.")
			return
		}
		checkin, ok := repo.RespondSeniorCheckin(profileIDFromQuery(r), strings.TrimSpace(r.PathValue("checkin_id")), status)
		if !ok {
			writeError(w, http.StatusNotFound, "SENIOR_CHECKIN_NOT_FOUND", "Senior checkin not found.")
			return
		}
		writeJSON(w, http.StatusOK, checkin)
	}
}

func createEmergencyEventHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.EmergencyEventRequest
		if !decodeBody(w, r, &input) {
			return
		}
		input.ProfileID = profileIDOrDefault(input.ProfileID)
		input.Phrase = strings.TrimSpace(input.Phrase)
		if input.Phrase == "" {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "phrase is required.")
			return
		}
		event, ok := repo.CreateEmergencyEvent(input)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_EMERGENCY_EVENT", "Emergency event is invalid.")
			return
		}
		writeJSON(w, http.StatusCreated, event)
	}
}

func cancelEmergencyEventHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event, ok := repo.CancelEmergencyEvent(strings.TrimSpace(r.PathValue("event_id")))
		if !ok {
			writeError(w, http.StatusNotFound, "EMERGENCY_EVENT_NOT_FOUND", "Emergency event not found or cannot be cancelled.")
			return
		}
		writeJSON(w, http.StatusOK, event)
	}
}

func guardianNotificationHandler(repo repositoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input model.GuardianNotificationRequest
		if !decodeBody(w, r, &input) {
			return
		}
		input.ProfileID = profileIDOrDefault(input.ProfileID)
		input.EmergencyEventID = strings.TrimSpace(input.EmergencyEventID)
		input.Message = strings.TrimSpace(input.Message)
		notification, ok := repo.SendGuardianNotification(input)
		if !ok {
			writeError(w, http.StatusBadRequest, "INVALID_GUARDIAN_NOTIFICATION", "Guardian notification is invalid.")
			return
		}
		writeJSON(w, http.StatusCreated, notification)
	}
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.")
		return false
	}
	return true
}

func profileIDFromQuery(r *http.Request) string {
	return profileIDOrDefault(r.URL.Query().Get("profileId"))
}

func profileIDOrDefault(profileID string) string {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		return defaultProfileID
	}
	return profileID
}

func withCORS(next http.Handler, origins []string) http.Handler {
	allowedOrigins := make(map[string]bool, len(origins))
	for _, origin := range origins {
		allowedOrigins[origin] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
