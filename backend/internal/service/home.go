package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

type HomeRepository interface {
	Profiles() []model.Profile
	Home(profileID string) (model.HomeResponse, bool)
	Login(profileID string) (model.LoginResponse, bool)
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
	SeniorCheckins(profileID string) ([]model.SeniorCheckin, bool)
	RespondSeniorCheckin(profileID string, checkinID string, status string) (model.SeniorCheckin, bool)
	CreateEmergencyEvent(input model.EmergencyEventRequest) (model.EmergencyEvent, bool)
	CancelEmergencyEvent(eventID string) (model.EmergencyEvent, bool)
}

// HomeCloner is implemented by repositories that need an explicit hydration
// step when a new profile is created (e.g. the in-memory repository, which
// keeps seed-derived home data in a map). Repositories that handle hydration
// internally (e.g. SQLite, via cloneProfileHome inside the create transaction)
// simply do not implement it; type-assertion at the call site keeps the
// service layer agnostic.
type HomeCloner interface {
	CloneProfileHome(profileID string, mode string) error
}

type ProfileManager interface {
	Profiles() []model.Profile
	CreateProfile(input model.ProfileRequest) (model.Profile, error)
	UpdateProfile(profileID string, input model.ProfileRequest) (model.Profile, error)
	AuthenticateProfile(profileID string, pin string, faceDescriptor string) (model.Profile, bool)
	LoginByFace(faceDescriptor string) (model.Profile, bool)
	HasProfile(profileID string) bool
}

type HomeService struct {
	repo           HomeRepository
	profileManager ProfileManager
}

func NewHomeService(repo HomeRepository) *HomeService {
	return &HomeService{repo: repo}
}

func NewHomeServiceWithProfiles(repo HomeRepository, profileManager ProfileManager) *HomeService {
	return &HomeService{repo: repo, profileManager: profileManager}
}

func (s *HomeService) Profiles() []model.Profile {
	if s.profileManager != nil {
		return s.profileManager.Profiles()
	}
	return s.repo.Profiles()
}

func (s *HomeService) Home(profileID string) (model.HomeResponse, bool) {
	home, ok := s.repo.Home(profileID)
	if ok {
		if s.profileManager != nil {
			for _, profile := range s.profileManager.Profiles() {
				if profile.ID == profileID {
					home.Profile = profile
					return home, true
				}
			}
		}
		return home, true
	}
	return s.profileHome(profileID)
}

func (s *HomeService) Login(profileID string) (model.LoginResponse, bool) {
	if s.profileManager != nil {
		profile, ok := s.profileManager.AuthenticateProfile(profileID, defaultPin, "")
		if ok {
			return model.LoginResponse{Token: "demo-token-" + profile.ID, Profile: profile}, true
		}
	}
	return s.repo.Login(profileID)
}

func (s *HomeService) AuthenticateProfile(profileID string, pin string, faceDescriptor string) (model.LoginResponse, bool) {
	if s.profileManager != nil {
		profile, ok := s.profileManager.AuthenticateProfile(profileID, pin, faceDescriptor)
		if ok {
			return model.LoginResponse{Token: "demo-token-" + profile.ID, Profile: profile}, true
		}
		return model.LoginResponse{}, false
	}
	return s.repo.Login(profileID)
}

func (s *HomeService) LoginByFace(faceDescriptor string) (model.LoginResponse, bool) {
	if s.profileManager == nil {
		return model.LoginResponse{}, false
	}
	profile, ok := s.profileManager.LoginByFace(faceDescriptor)
	if !ok {
		return model.LoginResponse{}, false
	}
	return model.LoginResponse{Token: "demo-token-" + profile.ID, Profile: profile}, true
}

func (s *HomeService) CreateProfile(input model.ProfileRequest) (model.Profile, error) {
	if s.profileManager == nil {
		return model.Profile{}, errInvalidProfile
	}
	profile, err := s.profileManager.CreateProfile(input)
	if err != nil {
		return model.Profile{}, err
	}
	if cloner, ok := s.repo.(HomeCloner); ok {
		if err := cloner.CloneProfileHome(profile.ID, profile.Mode); err != nil {
			return model.Profile{}, err
		}
	}
	return profile, nil
}

func (s *HomeService) UpdateProfile(profileID string, input model.ProfileRequest) (model.Profile, error) {
	if s.profileManager == nil {
		return model.Profile{}, errInvalidProfile
	}
	return s.profileManager.UpdateProfile(profileID, input)
}

func (s *HomeService) Apps(profileID string) ([]model.App, bool) {
	apps, ok := s.repo.Apps(profileID)
	if ok {
		return apps, true
	}
	home, ok := s.profileHome(profileID)
	if !ok {
		return nil, false
	}
	return home.Apps, true
}

func (s *HomeService) UpdateAppOrder(profileID string, appIDs []string) ([]model.App, bool) {
	return s.repo.UpdateAppOrder(profileID, appIDs)
}

func (s *HomeService) LaunchApp(profileID string, appID string) (model.AppLaunch, bool) {
	return s.repo.LaunchApp(profileID, appID)
}

func (s *HomeService) Cards(profileID string) ([]model.HomeCard, bool) {
	cards, ok := s.repo.Cards(profileID)
	if ok {
		return cards, true
	}
	home, ok := s.profileHome(profileID)
	if !ok {
		return nil, false
	}
	return home.Cards, true
}

func (s *HomeService) Devices() []model.Device {
	return s.repo.Devices()
}

func (s *HomeService) DeviceEvents() []model.DeviceEvent {
	return s.repo.DeviceEvents()
}

func (s *HomeService) CreateDeviceEvent(input model.CreateDeviceEventRequest) (model.DeviceEvent, bool) {
	return s.repo.CreateDeviceEvent(input)
}

func (s *HomeService) MarkDeviceEventRead(eventID string) (model.DeviceEvent, bool) {
	return s.repo.MarkDeviceEventRead(eventID)
}

func (s *HomeService) Recommendations(profileID string) ([]model.Recommendation, bool) {
	recommendations, ok := s.repo.Recommendations(profileID)
	if ok {
		return recommendations, true
	}
	home, ok := s.profileHome(profileID)
	if !ok {
		return nil, false
	}
	return home.Recommendations, true
}

func (s *HomeService) Ads(profileID string) ([]model.HomeAd, bool) {
	ads, ok := s.repo.Ads(profileID)
	if ok {
		return ads, true
	}
	home, ok := s.profileHome(profileID)
	if !ok {
		return nil, false
	}
	return home.Ads, true
}

func (s *HomeService) Routines(profileID string) ([]model.Routine, bool) {
	routines, ok := s.repo.Routines(profileID)
	if ok {
		return routines, true
	}
	home, ok := s.profileHome(profileID)
	if !ok {
		return nil, false
	}
	return home.Routines, true
}

func (s *HomeService) RunRoutine(profileID string, routineID string) (model.RoutineRun, bool) {
	return s.repo.RunRoutine(profileID, routineID)
}

func (s *HomeService) ParseVoiceCommand(input model.VoiceCommandRequest) model.VoiceCommandResponse {
	transcript := strings.ToLower(strings.TrimSpace(input.Transcript))
	source := strings.TrimSpace(input.Source)
	if source == "" {
		source = "transcript_mock"
	}

	if strings.Contains(transcript, "119") || strings.Contains(transcript, "구급") || strings.Contains(transcript, "살려") {
		return voiceResult("emergency_request", source, true, 0.94, map[string]string{"phrase": input.Transcript})
	}
	if strings.Contains(transcript, "영화") {
		return voiceResult("run_routine", source, false, 0.91, map[string]string{"routineId": "routine-movie"})
	}
	if strings.Contains(transcript, "손님") {
		return voiceResult("switch_profile", source, false, 0.86, map[string]string{"profileId": "profile-guest"})
	}
	if strings.Contains(transcript, "공기") || strings.Contains(transcript, "세탁") {
		return voiceResult("show_device_events", source, false, 0.78, map[string]string{"panel": "deviceEvents"})
	}
	return voiceResult("unknown", source, false, 0.32, map[string]string{})
}

func (s *HomeService) SeniorCheckins(profileID string) ([]model.SeniorCheckin, bool) {
	checkins, ok := s.repo.SeniorCheckins(profileID)
	if ok {
		return checkins, true
	}
	home, ok := s.profileHome(profileID)
	if !ok {
		return nil, false
	}
	return home.SeniorCheckins, true
}

func (s *HomeService) RespondSeniorCheckin(profileID string, checkinID string, status string) (model.SeniorCheckin, bool) {
	return s.repo.RespondSeniorCheckin(profileID, checkinID, status)
}

func (s *HomeService) CreateEmergencyEvent(input model.EmergencyEventRequest) (model.EmergencyEvent, bool) {
	return s.repo.CreateEmergencyEvent(input)
}

func (s *HomeService) CancelEmergencyEvent(eventID string) (model.EmergencyEvent, bool) {
	return s.repo.CancelEmergencyEvent(eventID)
}

func (s *HomeService) SendGuardianNotification(input model.GuardianNotificationRequest) (model.GuardianNotification, bool) {
	// Route through s.Home (not s.repo.Home) so the profile-manager override
	// in HomeService.Home applies — otherwise cloned profiles surface the
	// template profile name in the default message body.
	home, ok := s.Home(input.ProfileID)
	if !ok {
		return model.GuardianNotification{}, false
	}

	message := strings.TrimSpace(input.Message)
	if message == "" {
		message = home.Profile.Name + " 프로필에서 보호자 알림 mock이 생성되었습니다."
	}

	return model.GuardianNotification{
		ID:               fmt.Sprintf("guardian-notification-%s", input.ProfileID),
		ProfileID:        input.ProfileID,
		EmergencyEventID: strings.TrimSpace(input.EmergencyEventID),
		Status:           "guardian_notified_mock",
		Target:           "guardian_mock",
		Message:          message,
		CreatedAt:        nowKST(),
	}, true
}

func (s *HomeService) profileHome(profileID string) (model.HomeResponse, bool) {
	if s.profileManager == nil || !s.profileManager.HasProfile(profileID) {
		return model.HomeResponse{}, false
	}
	var profile model.Profile
	for _, candidate := range s.profileManager.Profiles() {
		if candidate.ID == profileID {
			profile = candidate
			break
		}
	}
	if profile.ID == "" {
		return model.HomeResponse{}, false
	}
	templateID := "profile-guest"
	if profile.Mode == "senior" {
		templateID = "profile-senior"
	}
	home, ok := s.repo.Home(templateID)
	if !ok {
		home, ok = s.repo.Home("profile-student")
	}
	if !ok {
		return model.HomeResponse{}, false
	}
	home.Profile = profile
	for index := range home.Cards {
		if home.Cards[index].Type == "explanation" {
			home.Cards[index].Reason = profile.Name + " 프로필에 맞춰 앱과 알림을 정렬했습니다."
		}
	}
	return home, true
}

func voiceResult(intent string, source string, requiresConfirmation bool, confidence float64, slots map[string]string) model.VoiceCommandResponse {
	return model.VoiceCommandResponse{
		Intent:               intent,
		Slots:                slots,
		Confidence:           confidence,
		Source:               source,
		RequiresConfirmation: requiresConfirmation,
	}
}

func nowKST() string {
	return time.Now().In(time.FixedZone("KST", 9*60*60)).Format(time.RFC3339)
}
