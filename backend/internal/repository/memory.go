package repository

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/seed"
)

type MemoryRepository struct {
	mu              sync.Mutex
	profiles        []model.Profile
	homes           map[string]model.HomeResponse
	devices         []model.Device
	deviceEvents    []model.DeviceEvent
	emergencyEvents []model.EmergencyEvent
	launchCount     int
	eventCount      int
	routineRunCount int
	emergencyCount  int
}

func NewMemoryRepository() *MemoryRepository {
	fixture := seed.NewFixture()
	deviceEvents := []model.DeviceEvent{}
	if home, ok := fixture.Homes["profile-student"]; ok {
		deviceEvents = append(deviceEvents, home.DeviceEvents...)
	}
	return &MemoryRepository{
		profiles:     fixture.Profiles,
		homes:        fixture.Homes,
		devices:      fixture.Devices,
		deviceEvents: deviceEvents,
	}
}

// CloneProfileHome hydrates a home slot for profileID by deep-copying the seed
// home associated with the given mode. Idempotent: returns nil without touching
// state when a home slot for profileID already exists. Errors are reserved for
// genuinely unrecoverable conditions; an unknown mode falls through to the
// guest template (matching templateProfileID semantics).
func (r *MemoryRepository) CloneProfileHome(profileID string, mode string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.homes[profileID]; exists {
		return nil
	}

	templateID := templateProfileID(mode)
	template, ok := r.homes[templateID]
	if !ok {
		template, ok = r.homes["profile-student"]
		if !ok {
			return fmt.Errorf("clone profile home: no template available")
		}
	}

	// Devices and DeviceEvents are intentionally omitted: Home() overwrites
	// them from the repo-global r.devices / r.deviceEvents on every read,
	// so populating them here would be dead state and misleading to readers.
	clone := model.HomeResponse{
		Profile:         template.Profile,
		Apps:            append([]model.App(nil), template.Apps...),
		Cards:           append([]model.HomeCard(nil), template.Cards...),
		Routines:        cloneRoutines(template.Routines),
		SeniorCheckins:  append([]model.SeniorCheckin(nil), template.SeniorCheckins...),
		Recommendations: append([]model.Recommendation(nil), template.Recommendations...),
		Ads:             append([]model.HomeAd(nil), template.Ads...),
	}
	r.homes[profileID] = clone
	return nil
}

func cloneRoutines(routines []model.Routine) []model.Routine {
	if routines == nil {
		return nil
	}
	cloned := make([]model.Routine, len(routines))
	for index, routine := range routines {
		cloned[index] = routine
		cloned[index].Actions = append([]model.RoutineAction(nil), routine.Actions...)
	}
	return cloned
}

func (r *MemoryRepository) Profiles() []model.Profile {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]model.Profile(nil), r.profiles...)
}

func (r *MemoryRepository) Home(profileID string) (model.HomeResponse, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return model.HomeResponse{}, false
	}
	home.Devices = append([]model.Device(nil), r.devices...)
	home.DeviceEvents = append([]model.DeviceEvent(nil), r.deviceEvents...)
	return home, ok
}

func (r *MemoryRepository) Login(profileID string) (model.LoginResponse, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	profile, ok := r.findProfile(profileID)
	if !ok {
		return model.LoginResponse{}, false
	}
	return model.LoginResponse{
		Token:   "demo-token-" + profile.ID,
		Profile: profile,
	}, true
}

func (r *MemoryRepository) Apps(profileID string) ([]model.App, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return nil, false
	}
	apps := append([]model.App(nil), home.Apps...)
	sort.Slice(apps, func(i, j int) bool {
		return apps[i].Position < apps[j].Position
	})
	return apps, true
}

func (r *MemoryRepository) UpdateAppOrder(profileID string, appIDs []string) ([]model.App, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok || len(appIDs) != len(home.Apps) {
		return nil, false
	}

	appByID := make(map[string]model.App, len(home.Apps))
	for _, app := range home.Apps {
		appByID[app.ID] = app
	}

	ordered := make([]model.App, 0, len(appIDs))
	seen := make(map[string]bool, len(appIDs))
	for position, appID := range appIDs {
		app, exists := appByID[appID]
		if !exists || seen[appID] {
			return nil, false
		}
		seen[appID] = true
		app.Position = position
		ordered = append(ordered, app)
	}
	home.Apps = ordered
	r.homes[profileID] = home
	return append([]model.App(nil), ordered...), true
}

func (r *MemoryRepository) LaunchApp(profileID string, appID string) (model.AppLaunch, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return model.AppLaunch{}, false
	}
	if !containsApp(home.Apps, appID) {
		return model.AppLaunch{}, false
	}
	r.launchCount++
	return model.AppLaunch{
		ID:        fmt.Sprintf("launch-%03d", r.launchCount),
		AppID:     appID,
		ProfileID: profileID,
		Status:    "launched_mock",
		CreatedAt: nowKST(),
	}, true
}

func (r *MemoryRepository) Cards(profileID string) ([]model.HomeCard, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return nil, false
	}
	return append([]model.HomeCard(nil), home.Cards...), true
}

func (r *MemoryRepository) Devices() []model.Device {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]model.Device(nil), r.devices...)
}

func (r *MemoryRepository) DeviceEvents() []model.DeviceEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]model.DeviceEvent(nil), r.deviceEvents...)
}

func (r *MemoryRepository) CreateDeviceEvent(input model.CreateDeviceEventRequest) (model.DeviceEvent, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.containsDevice(input.DeviceID) || !isSeverity(input.Severity) {
		return model.DeviceEvent{}, false
	}
	r.eventCount++
	event := model.DeviceEvent{
		ID:        fmt.Sprintf("event-custom-%03d", r.eventCount),
		DeviceID:  input.DeviceID,
		Severity:  input.Severity,
		Message:   strings.TrimSpace(input.Message),
		Read:      false,
		CreatedAt: nowKST(),
	}
	r.deviceEvents = append([]model.DeviceEvent{event}, r.deviceEvents...)
	return event, true
}

func (r *MemoryRepository) MarkDeviceEventRead(eventID string) (model.DeviceEvent, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for index, event := range r.deviceEvents {
		if event.ID == eventID {
			event.Read = true
			r.deviceEvents[index] = event
			return event, true
		}
	}
	return model.DeviceEvent{}, false
}

func (r *MemoryRepository) Recommendations(profileID string) ([]model.Recommendation, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return nil, false
	}
	return append([]model.Recommendation(nil), home.Recommendations...), true
}

func (r *MemoryRepository) Ads(profileID string) ([]model.HomeAd, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return nil, false
	}
	return append([]model.HomeAd(nil), home.Ads...), true
}

func (r *MemoryRepository) Routines(profileID string) ([]model.Routine, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return nil, false
	}
	return append([]model.Routine(nil), home.Routines...), true
}

func (r *MemoryRepository) RunRoutine(profileID string, routineID string) (model.RoutineRun, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return model.RoutineRun{}, false
	}
	for _, routine := range home.Routines {
		if routine.ID == routineID {
			r.routineRunCount++
			return model.RoutineRun{
				ID:        fmt.Sprintf("routine-run-%03d", r.routineRunCount),
				RoutineID: routine.ID,
				Status:    "completed_mock",
				Actions:   append([]model.RoutineAction(nil), routine.Actions...),
				CreatedAt: nowKST(),
			}, true
		}
	}
	return model.RoutineRun{}, false
}

func (r *MemoryRepository) SeniorCheckins(profileID string) ([]model.SeniorCheckin, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return nil, false
	}
	return append([]model.SeniorCheckin(nil), home.SeniorCheckins...), true
}

func (r *MemoryRepository) RespondSeniorCheckin(profileID string, checkinID string, status string) (model.SeniorCheckin, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	home, ok := r.homes[profileID]
	if !ok {
		return model.SeniorCheckin{}, false
	}
	for index, checkin := range home.SeniorCheckins {
		if checkin.ID == checkinID {
			checkin.Status = status
			home.SeniorCheckins[index] = checkin
			r.homes[profileID] = home
			return checkin, true
		}
	}
	return model.SeniorCheckin{}, false
}

func (r *MemoryRepository) CreateEmergencyEvent(input model.EmergencyEventRequest) (model.EmergencyEvent, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.homes[input.ProfileID]; !ok {
		return model.EmergencyEvent{}, false
	}
	r.emergencyCount++
	event := model.EmergencyEvent{
		ID:           fmt.Sprintf("emergency-%03d", r.emergencyCount),
		ProfileID:    input.ProfileID,
		Phrase:       strings.TrimSpace(input.Phrase),
		Status:       "pending",
		CountdownSec: 15,
		NotifyTarget: "guardian_mock",
		CreatedAt:    nowKST(),
	}
	r.emergencyEvents = append([]model.EmergencyEvent{event}, r.emergencyEvents...)
	return event, true
}

func (r *MemoryRepository) CancelEmergencyEvent(eventID string) (model.EmergencyEvent, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for index, event := range r.emergencyEvents {
		if event.ID == eventID {
			if event.Status != "pending" {
				return model.EmergencyEvent{}, false
			}
			event.Status = "cancelled"
			event.CancelledAt = nowKST()
			r.emergencyEvents[index] = event
			return event, true
		}
	}
	return model.EmergencyEvent{}, false
}

func (r *MemoryRepository) findProfile(profileID string) (model.Profile, bool) {
	for _, profile := range r.profiles {
		if profile.ID == profileID {
			return profile, true
		}
	}
	return model.Profile{}, false
}

func (r *MemoryRepository) containsDevice(deviceID string) bool {
	for _, device := range r.devices {
		if device.ID == deviceID {
			return true
		}
	}
	return false
}

func containsApp(apps []model.App, appID string) bool {
	for _, app := range apps {
		if app.ID == appID {
			return true
		}
	}
	return false
}

func isSeverity(severity string) bool {
	return severity == "info" || severity == "warning" || severity == "critical"
}

func nowKST() string {
	return time.Now().In(time.FixedZone("KST", 9*60*60)).Format(time.RFC3339)
}
