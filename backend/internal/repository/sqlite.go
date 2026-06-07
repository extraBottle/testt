package repository

import (
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/seed"
)

const demoUserID = "user-demo"

type SQLiteRepository struct {
	db              *sql.DB
	mu              sync.Mutex
	eventCount      int
	launchCount     int
	routineRunCount int
	emergencyCount  int
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) SeedIfEmpty(fixture seed.Fixture) error {
	var count int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM profiles").Scan(&count); err != nil {
		return fmt.Errorf("count profiles: %w", err)
	}
	if count > 0 {
		return r.EnsureProfileCredentials()
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		"INSERT INTO users (id, email, display_name, created_at) VALUES (?, ?, ?, ?)",
		demoUserID, "demo@example.local", "Demo User", nowKST(),
	); err != nil {
		return fmt.Errorf("seed user: %w", err)
	}

	apps := collectApps(fixture)
	routines := collectRoutines(fixture)
	cards := collectCards(fixture)
	recommendations := collectRecommendations(fixture)
	ads := collectAds(fixture)
	events := collectEvents(fixture)
	checkins := collectCheckins(fixture)

	for _, profile := range fixture.Profiles {
		if _, err := tx.Exec(
			"INSERT INTO profiles (id, user_id, name, mode, preference_tags) VALUES (?, ?, ?, ?, ?)",
			profile.ID, demoUserID, profile.Name, profile.Mode, strings.Join(profile.PreferenceTags, ","),
		); err != nil {
			return fmt.Errorf("seed profile %s: %w", profile.ID, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO profile_credentials (profile_id, pin, updated_at) VALUES (?, ?, ?)",
			profile.ID, "0000", nowKST(),
		); err != nil {
			return fmt.Errorf("seed profile credentials %s: %w", profile.ID, err)
		}
	}

	for _, app := range apps {
		if _, err := tx.Exec(
			"INSERT INTO apps (id, name, launch_url, icon, category) VALUES (?, ?, ?, ?, ?)",
			app.ID, app.Name, "", app.Icon, app.Category,
		); err != nil {
			return fmt.Errorf("seed app %s: %w", app.ID, err)
		}
		for _, profile := range fixture.Profiles {
			if _, err := tx.Exec(
				"INSERT INTO user_app_layouts (id, profile_id, app_id, position, pinned) VALUES (?, ?, ?, ?, ?)",
				profile.ID+"-"+app.ID, profile.ID, app.ID, app.Position, boolToInt(app.Pinned),
			); err != nil {
				return fmt.Errorf("seed app layout %s/%s: %w", profile.ID, app.ID, err)
			}
		}
	}

	for _, device := range fixture.Devices {
		if _, err := tx.Exec(
			"INSERT INTO devices (id, name, room, device_type, status, online, provider) VALUES (?, ?, ?, ?, ?, ?, ?)",
			device.ID, device.Name, device.Room, device.Type, device.Status, boolToInt(device.Online), device.Provider,
		); err != nil {
			return fmt.Errorf("seed device %s: %w", device.ID, err)
		}
	}

	for _, card := range cards {
		if _, err := tx.Exec(
			"INSERT INTO home_cards (id, profile_id, card_type, title, reason, severity) VALUES (?, ?, ?, ?, ?, ?)",
			card.ID, card.ProfileID, card.Type, card.Title, card.Reason, card.Severity,
		); err != nil {
			return fmt.Errorf("seed home card %s: %w", card.ID, err)
		}
	}

	for _, routine := range routines {
		if _, err := tx.Exec(
			"INSERT INTO routines (id, name, trigger_type, requires_confirmation) VALUES (?, ?, ?, ?)",
			routine.ID, routine.Name, routine.TriggerType, boolToInt(routine.RequiresConfirmation),
		); err != nil {
			return fmt.Errorf("seed routine %s: %w", routine.ID, err)
		}
		for index, action := range routine.Actions {
			if _, err := tx.Exec(
				"INSERT INTO routine_actions (id, routine_id, device_id, command, value) VALUES (?, ?, ?, ?, ?)",
				fmt.Sprintf("%s-action-%03d", routine.ID, index), routine.ID, action.DeviceID, action.Command, action.Value,
			); err != nil {
				return fmt.Errorf("seed routine action %s/%d: %w", routine.ID, index, err)
			}
		}
	}

	for _, event := range events {
		if _, err := tx.Exec(
			"INSERT INTO device_events (id, device_id, severity, message, read, created_at) VALUES (?, ?, ?, ?, ?, ?)",
			event.ID, event.DeviceID, event.Severity, event.Message, boolToInt(event.Read), event.CreatedAt,
		); err != nil {
			return fmt.Errorf("seed device event %s: %w", event.ID, err)
		}
	}

	for _, checkin := range checkins {
		if _, err := tx.Exec(
			"INSERT INTO senior_checkins (id, profile_id, status, reason, due_at) VALUES (?, ?, ?, ?, ?)",
			checkin.ID, checkin.ProfileID, checkin.Status, checkin.Reason, checkin.DueAt,
		); err != nil {
			return fmt.Errorf("seed senior checkin %s: %w", checkin.ID, err)
		}
	}

	for _, recommendation := range recommendations {
		if _, err := tx.Exec(
			"INSERT INTO recommendations (id, profile_id, title, category, reason) VALUES (?, ?, ?, ?, ?)",
			recommendation.ID, recommendation.ProfileID, recommendation.Title, recommendation.Category, recommendation.Reason,
		); err != nil {
			return fmt.Errorf("seed recommendation %s: %w", recommendation.ID, err)
		}
	}

	for _, ad := range ads {
		if _, err := tx.Exec(
			"INSERT INTO ads (id, slot, title, brand, mock_only) VALUES (?, ?, ?, ?, ?)",
			ad.ID, ad.Slot, ad.Title, ad.Brand, boolToInt(ad.MockOnly),
		); err != nil {
			return fmt.Errorf("seed ad %s: %w", ad.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) EnsureProfileCredentials() error {
	for _, profile := range r.Profiles() {
		if _, _, ok := r.profileCredentials(profile.ID); ok {
			continue
		}
		if _, err := r.db.Exec(
			"INSERT INTO profile_credentials (profile_id, pin, updated_at) VALUES (?, ?, ?)",
			profile.ID, "0000", nowKST(),
		); err != nil {
			return fmt.Errorf("ensure profile credentials %s: %w", profile.ID, err)
		}
	}
	return nil
}

func (r *SQLiteRepository) Profiles() []model.Profile {
	rows, err := r.db.Query(`
		SELECT p.id, p.name, p.mode, p.preference_tags, COALESCE(c.face_descriptor, '')
		FROM profiles p
		LEFT JOIN profile_credentials c ON c.profile_id = p.id
		ORDER BY p.id
	`)
	if err != nil {
		return []model.Profile{}
	}
	defer rows.Close()

	profiles := []model.Profile{}
	for rows.Next() {
		var tags string
		var faceDescriptor string
		profile := model.Profile{}
		if err := rows.Scan(&profile.ID, &profile.Name, &profile.Mode, &tags, &faceDescriptor); err != nil {
			return []model.Profile{}
		}
		profile.PreferenceTags = splitTags(tags)
		profile.HasFace = strings.TrimSpace(faceDescriptor) != ""
		profiles = append(profiles, profile)
	}
	return profiles
}

func (r *SQLiteRepository) CreateProfile(input model.ProfileRequest) (model.Profile, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Mode = strings.TrimSpace(input.Mode)
	input.Pin = strings.TrimSpace(input.Pin)
	if input.Name == "" || !isProfileMode(input.Mode) || !isPin(input.Pin) {
		return model.Profile{}, fmt.Errorf("invalid profile")
	}

	existing := r.sqliteProfilesForID()
	profileID := uniqueSQLiteProfileID(existing, input.Name)
	now := nowKST()
	tx, err := r.db.Begin()
	if err != nil {
		return model.Profile{}, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		"INSERT INTO profiles (id, user_id, name, mode, preference_tags) VALUES (?, ?, ?, ?, ?)",
		profileID, demoUserID, input.Name, input.Mode, strings.Join(cleanTags(input.PreferenceTags), ","),
	); err != nil {
		return model.Profile{}, err
	}
	if _, err := tx.Exec(
		"INSERT INTO profile_credentials (profile_id, pin, face_descriptor, face_image_path, face_captured_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		profileID, input.Pin, normalizeFaceDescriptor(input.FaceDescriptor), "", capturedAt(input.FaceDescriptor), now,
	); err != nil {
		return model.Profile{}, err
	}
	if err := r.cloneProfileHome(tx, templateProfileID(input.Mode), profileID); err != nil {
		return model.Profile{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Profile{}, err
	}
	profile, ok := r.profile(profileID)
	if !ok {
		return model.Profile{}, fmt.Errorf("created profile missing")
	}
	return profile, nil
}

func (r *SQLiteRepository) UpdateProfile(profileID string, input model.ProfileRequest) (model.Profile, error) {
	profileID = strings.TrimSpace(profileID)
	input.Name = strings.TrimSpace(input.Name)
	input.Mode = strings.TrimSpace(input.Mode)
	input.Pin = strings.TrimSpace(input.Pin)
	if profileID == "" || input.Name == "" || !isProfileMode(input.Mode) || !isPin(input.Pin) {
		return model.Profile{}, fmt.Errorf("invalid profile")
	}

	faceDescriptor := normalizeFaceDescriptor(input.FaceDescriptor)
	if _, err := r.db.Exec(
		"UPDATE profiles SET name = ?, mode = ?, preference_tags = ? WHERE id = ?",
		input.Name, input.Mode, strings.Join(cleanTags(input.PreferenceTags), ","), profileID,
	); err != nil {
		return model.Profile{}, err
	}
	if faceDescriptor == "" {
		if _, err := r.db.Exec(
			"UPDATE profile_credentials SET pin = ?, updated_at = ? WHERE profile_id = ?",
			input.Pin, nowKST(), profileID,
		); err != nil {
			return model.Profile{}, err
		}
	} else if _, err := r.db.Exec(
		"UPDATE profile_credentials SET pin = ?, face_descriptor = ?, face_captured_at = ?, updated_at = ? WHERE profile_id = ?",
		input.Pin, faceDescriptor, nowKST(), nowKST(), profileID,
	); err != nil {
		return model.Profile{}, err
	}
	profile, ok := r.profile(profileID)
	if !ok {
		return model.Profile{}, fmt.Errorf("profile not found")
	}
	return profile, nil
}

func (r *SQLiteRepository) AuthenticateProfile(profileID string, pin string, faceDescriptor string) (model.Profile, bool) {
	profile, ok := r.profile(profileID)
	if !ok {
		return model.Profile{}, false
	}
	storedPin, storedFace, ok := r.profileCredentials(profileID)
	if !ok {
		return model.Profile{}, false
	}
	if strings.TrimSpace(faceDescriptor) != "" && storedFace != "" && faceDistance(faceDescriptor, storedFace) <= 10 {
		return profile, true
	}
	if strings.TrimSpace(pin) == storedPin {
		return profile, true
	}
	return model.Profile{}, false
}

func (r *SQLiteRepository) LoginByFace(faceDescriptor string) (model.Profile, bool) {
	faceDescriptor = normalizeFaceDescriptor(faceDescriptor)
	if faceDescriptor == "" {
		return model.Profile{}, false
	}
	rows, err := r.db.Query(`
		SELECT p.id, p.name, p.mode, p.preference_tags, c.face_descriptor
		FROM profiles p
		JOIN profile_credentials c ON c.profile_id = p.id
		WHERE c.face_descriptor != ''
	`)
	if err != nil {
		return model.Profile{}, false
	}
	defer rows.Close()

	var best model.Profile
	bestDistance := 65
	for rows.Next() {
		var tags string
		var storedFace string
		profile := model.Profile{}
		if err := rows.Scan(&profile.ID, &profile.Name, &profile.Mode, &tags, &storedFace); err != nil {
			return model.Profile{}, false
		}
		distance := faceDistance(faceDescriptor, storedFace)
		if distance < bestDistance {
			profile.PreferenceTags = splitTags(tags)
			profile.HasFace = true
			best = profile
			bestDistance = distance
		}
	}
	if best.ID == "" || bestDistance > 10 {
		return model.Profile{}, false
	}
	return best, true
}

func (r *SQLiteRepository) HasProfile(profileID string) bool {
	_, ok := r.profile(profileID)
	return ok
}

func (r *SQLiteRepository) Home(profileID string) (model.HomeResponse, bool) {
	profile, ok := r.profile(profileID)
	if !ok {
		return model.HomeResponse{}, false
	}
	apps, _ := r.Apps(profileID)
	cards, _ := r.Cards(profileID)
	routines, _ := r.Routines(profileID)
	checkins, _ := r.SeniorCheckins(profileID)
	recommendations, _ := r.Recommendations(profileID)
	ads, _ := r.Ads(profileID)
	return model.HomeResponse{
		Profile:         profile,
		Apps:            apps,
		Cards:           cards,
		Devices:         r.Devices(),
		Routines:        routines,
		DeviceEvents:    r.DeviceEvents(),
		SeniorCheckins:  checkins,
		Recommendations: recommendations,
		Ads:             ads,
	}, true
}

func (r *SQLiteRepository) Login(profileID string) (model.LoginResponse, bool) {
	profile, ok := r.profile(profileID)
	if !ok {
		return model.LoginResponse{}, false
	}
	return model.LoginResponse{Token: "demo-token-" + profile.ID, Profile: profile}, true
}

func (r *SQLiteRepository) Apps(profileID string) ([]model.App, bool) {
	if _, ok := r.profile(profileID); !ok {
		return nil, false
	}
	rows, err := r.db.Query(`
		SELECT a.id, a.name, a.category, a.icon, l.position, l.pinned
		FROM user_app_layouts l
		JOIN apps a ON a.id = l.app_id
		WHERE l.profile_id = ?
		ORDER BY l.position
	`, profileID)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	apps := []model.App{}
	for rows.Next() {
		var pinned int
		app := model.App{}
		if err := rows.Scan(&app.ID, &app.Name, &app.Category, &app.Icon, &app.Position, &pinned); err != nil {
			return nil, false
		}
		app.Pinned = intToBool(pinned)
		apps = append(apps, app)
	}
	return apps, true
}

func (r *SQLiteRepository) UpdateAppOrder(profileID string, appIDs []string) ([]model.App, bool) {
	apps, ok := r.Apps(profileID)
	if !ok || len(apps) != len(appIDs) {
		return nil, false
	}
	appByID := make(map[string]bool, len(apps))
	for _, app := range apps {
		appByID[app.ID] = true
	}
	seen := make(map[string]bool, len(appIDs))
	tx, err := r.db.Begin()
	if err != nil {
		return nil, false
	}
	defer tx.Rollback()
	for position, appID := range appIDs {
		if !appByID[appID] || seen[appID] {
			return nil, false
		}
		seen[appID] = true
		if _, err := tx.Exec(
			"UPDATE user_app_layouts SET position = ? WHERE profile_id = ? AND app_id = ?",
			position, profileID, appID,
		); err != nil {
			return nil, false
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, false
	}
	return r.Apps(profileID)
}

func (r *SQLiteRepository) LaunchApp(profileID string, appID string) (model.AppLaunch, bool) {
	if !r.hasApp(profileID, appID) {
		return model.AppLaunch{}, false
	}
	r.mu.Lock()
	r.launchCount++
	id := sqliteID("launch", r.launchCount)
	r.mu.Unlock()
	launch := model.AppLaunch{
		ID:        id,
		AppID:     appID,
		ProfileID: profileID,
		Status:    "launched_mock",
		CreatedAt: nowKST(),
	}
	if _, err := r.db.Exec(
		"INSERT INTO app_launches (id, profile_id, app_id, status, created_at) VALUES (?, ?, ?, ?, ?)",
		launch.ID, launch.ProfileID, launch.AppID, launch.Status, launch.CreatedAt,
	); err != nil {
		return model.AppLaunch{}, false
	}
	return launch, true
}

func (r *SQLiteRepository) Cards(profileID string) ([]model.HomeCard, bool) {
	if _, ok := r.profile(profileID); !ok {
		return nil, false
	}
	rows, err := r.db.Query("SELECT id, card_type, title, reason, severity FROM home_cards WHERE profile_id = ? ORDER BY id", profileID)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	cards := []model.HomeCard{}
	for rows.Next() {
		card := model.HomeCard{}
		if err := rows.Scan(&card.ID, &card.Type, &card.Title, &card.Reason, &card.Severity); err != nil {
			return nil, false
		}
		cards = append(cards, card)
	}
	return cards, true
}

func (r *SQLiteRepository) Devices() []model.Device {
	rows, err := r.db.Query("SELECT id, name, room, device_type, status, online, provider FROM devices ORDER BY id")
	if err != nil {
		return []model.Device{}
	}
	defer rows.Close()

	devices := []model.Device{}
	for rows.Next() {
		var online int
		device := model.Device{}
		if err := rows.Scan(&device.ID, &device.Name, &device.Room, &device.Type, &device.Status, &online, &device.Provider); err != nil {
			return []model.Device{}
		}
		device.Online = intToBool(online)
		devices = append(devices, device)
	}
	return devices
}

func (r *SQLiteRepository) DeviceEvents() []model.DeviceEvent {
	rows, err := r.db.Query("SELECT id, device_id, severity, message, read, created_at FROM device_events ORDER BY created_at")
	if err != nil {
		return []model.DeviceEvent{}
	}
	defer rows.Close()

	events := []model.DeviceEvent{}
	for rows.Next() {
		var read int
		event := model.DeviceEvent{}
		if err := rows.Scan(&event.ID, &event.DeviceID, &event.Severity, &event.Message, &read, &event.CreatedAt); err != nil {
			return []model.DeviceEvent{}
		}
		event.Read = intToBool(read)
		events = append(events, event)
	}
	return events
}

func (r *SQLiteRepository) CreateDeviceEvent(input model.CreateDeviceEventRequest) (model.DeviceEvent, bool) {
	if !isSeverity(input.Severity) || !r.hasDevice(input.DeviceID) {
		return model.DeviceEvent{}, false
	}
	r.mu.Lock()
	r.eventCount++
	id := sqliteID("event-custom", r.eventCount)
	r.mu.Unlock()
	event := model.DeviceEvent{
		ID:        id,
		DeviceID:  input.DeviceID,
		Severity:  input.Severity,
		Message:   strings.TrimSpace(input.Message),
		Read:      false,
		CreatedAt: nowKST(),
	}
	if _, err := r.db.Exec(
		"INSERT INTO device_events (id, device_id, severity, message, read, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		event.ID, event.DeviceID, event.Severity, event.Message, boolToInt(event.Read), event.CreatedAt,
	); err != nil {
		return model.DeviceEvent{}, false
	}
	return event, true
}

func (r *SQLiteRepository) MarkDeviceEventRead(eventID string) (model.DeviceEvent, bool) {
	if _, err := r.db.Exec("UPDATE device_events SET read = 1 WHERE id = ?", eventID); err != nil {
		return model.DeviceEvent{}, false
	}
	return r.deviceEvent(eventID)
}

func (r *SQLiteRepository) Recommendations(profileID string) ([]model.Recommendation, bool) {
	if _, ok := r.profile(profileID); !ok {
		return nil, false
	}
	rows, err := r.db.Query("SELECT id, title, category, reason FROM recommendations WHERE profile_id = ? ORDER BY id", profileID)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	recommendations := []model.Recommendation{}
	for rows.Next() {
		recommendation := model.Recommendation{}
		if err := rows.Scan(&recommendation.ID, &recommendation.Title, &recommendation.Category, &recommendation.Reason); err != nil {
			return nil, false
		}
		recommendations = append(recommendations, recommendation)
	}
	return recommendations, true
}

func (r *SQLiteRepository) Ads(profileID string) ([]model.HomeAd, bool) {
	if _, ok := r.profile(profileID); !ok {
		return nil, false
	}
	rows, err := r.db.Query("SELECT id, slot, title, brand, mock_only FROM ads ORDER BY id")
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	ads := []model.HomeAd{}
	for rows.Next() {
		var mockOnly int
		ad := model.HomeAd{}
		if err := rows.Scan(&ad.ID, &ad.Slot, &ad.Title, &ad.Brand, &mockOnly); err != nil {
			return nil, false
		}
		ad.MockOnly = intToBool(mockOnly)
		ads = append(ads, ad)
	}
	return ads, true
}

func (r *SQLiteRepository) Routines(profileID string) ([]model.Routine, bool) {
	if _, ok := r.profile(profileID); !ok {
		return nil, false
	}
	rows, err := r.db.Query("SELECT id, name, trigger_type, requires_confirmation FROM routines ORDER BY id")
	if err != nil {
		return nil, false
	}

	routines := []model.Routine{}
	for rows.Next() {
		var requiresConfirmation int
		routine := model.Routine{}
		if err := rows.Scan(&routine.ID, &routine.Name, &routine.TriggerType, &requiresConfirmation); err != nil {
			rows.Close()
			return nil, false
		}
		routine.RequiresConfirmation = intToBool(requiresConfirmation)
		routines = append(routines, routine)
	}
	rows.Close()
	for index := range routines {
		routines[index].Actions = r.routineActions(routines[index].ID)
	}
	return routines, true
}

func (r *SQLiteRepository) RunRoutine(profileID string, routineID string) (model.RoutineRun, bool) {
	routines, ok := r.Routines(profileID)
	if !ok {
		return model.RoutineRun{}, false
	}
	for _, routine := range routines {
		if routine.ID == routineID {
			r.mu.Lock()
			r.routineRunCount++
			id := sqliteID("routine-run", r.routineRunCount)
			r.mu.Unlock()
			run := model.RoutineRun{
				ID:        id,
				RoutineID: routine.ID,
				Status:    "completed_mock",
				Actions:   append([]model.RoutineAction(nil), routine.Actions...),
				CreatedAt: nowKST(),
			}
			if _, err := r.db.Exec(
				"INSERT INTO routine_runs (id, profile_id, routine_id, status, created_at) VALUES (?, ?, ?, ?, ?)",
				run.ID, profileID, run.RoutineID, run.Status, run.CreatedAt,
			); err != nil {
				return model.RoutineRun{}, false
			}
			return run, true
		}
	}
	return model.RoutineRun{}, false
}

func (r *SQLiteRepository) SeniorCheckins(profileID string) ([]model.SeniorCheckin, bool) {
	if _, ok := r.profile(profileID); !ok {
		return nil, false
	}
	rows, err := r.db.Query("SELECT id, status, reason, due_at FROM senior_checkins WHERE profile_id = ? ORDER BY due_at", profileID)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	checkins := []model.SeniorCheckin{}
	for rows.Next() {
		checkin := model.SeniorCheckin{}
		if err := rows.Scan(&checkin.ID, &checkin.Status, &checkin.Reason, &checkin.DueAt); err != nil {
			return nil, false
		}
		checkins = append(checkins, checkin)
	}
	return checkins, true
}

func (r *SQLiteRepository) RespondSeniorCheckin(profileID string, checkinID string, status string) (model.SeniorCheckin, bool) {
	if _, err := r.db.Exec(
		"UPDATE senior_checkins SET status = ?, responded_at = ? WHERE profile_id = ? AND id = ?",
		status, nowKST(), profileID, checkinID,
	); err != nil {
		return model.SeniorCheckin{}, false
	}
	return r.seniorCheckin(profileID, checkinID)
}

func (r *SQLiteRepository) CreateEmergencyEvent(input model.EmergencyEventRequest) (model.EmergencyEvent, bool) {
	if _, ok := r.profile(input.ProfileID); !ok {
		return model.EmergencyEvent{}, false
	}
	r.mu.Lock()
	r.emergencyCount++
	id := sqliteID("emergency", r.emergencyCount)
	r.mu.Unlock()
	event := model.EmergencyEvent{
		ID:           id,
		ProfileID:    input.ProfileID,
		Phrase:       strings.TrimSpace(input.Phrase),
		Status:       "pending",
		CountdownSec: 15,
		NotifyTarget: "guardian_mock",
		CreatedAt:    nowKST(),
	}
	if _, err := r.db.Exec(
		"INSERT INTO emergency_events (id, profile_id, phrase, status, countdown_sec, notify_target, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		event.ID, event.ProfileID, event.Phrase, event.Status, event.CountdownSec, event.NotifyTarget, event.CreatedAt,
	); err != nil {
		return model.EmergencyEvent{}, false
	}
	return event, true
}

func (r *SQLiteRepository) CancelEmergencyEvent(eventID string) (model.EmergencyEvent, bool) {
	if _, err := r.db.Exec(
		"UPDATE emergency_events SET status = 'cancelled', cancelled_at = ? WHERE id = ? AND status = 'pending'",
		nowKST(), eventID,
	); err != nil {
		return model.EmergencyEvent{}, false
	}
	return r.emergencyEvent(eventID)
}

func (r *SQLiteRepository) profile(profileID string) (model.Profile, bool) {
	var tags string
	var faceDescriptor string
	profile := model.Profile{}
	err := r.db.QueryRow(`
		SELECT p.id, p.name, p.mode, p.preference_tags, COALESCE(c.face_descriptor, '')
		FROM profiles p
		LEFT JOIN profile_credentials c ON c.profile_id = p.id
		WHERE p.id = ?
	`, profileID).Scan(&profile.ID, &profile.Name, &profile.Mode, &tags, &faceDescriptor)
	if err != nil {
		return model.Profile{}, false
	}
	profile.PreferenceTags = splitTags(tags)
	profile.HasFace = strings.TrimSpace(faceDescriptor) != ""
	return profile, true
}

func (r *SQLiteRepository) profileCredentials(profileID string) (string, string, bool) {
	var pin string
	var faceDescriptor string
	err := r.db.QueryRow(
		"SELECT pin, face_descriptor FROM profile_credentials WHERE profile_id = ?",
		profileID,
	).Scan(&pin, &faceDescriptor)
	return pin, faceDescriptor, err == nil
}

func (r *SQLiteRepository) deviceEvent(eventID string) (model.DeviceEvent, bool) {
	var read int
	event := model.DeviceEvent{}
	err := r.db.QueryRow("SELECT id, device_id, severity, message, read, created_at FROM device_events WHERE id = ?", eventID).
		Scan(&event.ID, &event.DeviceID, &event.Severity, &event.Message, &read, &event.CreatedAt)
	if err != nil {
		return model.DeviceEvent{}, false
	}
	event.Read = intToBool(read)
	return event, true
}

func (r *SQLiteRepository) seniorCheckin(profileID string, checkinID string) (model.SeniorCheckin, bool) {
	checkin := model.SeniorCheckin{}
	err := r.db.QueryRow(
		"SELECT id, status, reason, due_at FROM senior_checkins WHERE profile_id = ? AND id = ?",
		profileID, checkinID,
	).Scan(&checkin.ID, &checkin.Status, &checkin.Reason, &checkin.DueAt)
	if err != nil {
		return model.SeniorCheckin{}, false
	}
	return checkin, true
}

func (r *SQLiteRepository) emergencyEvent(eventID string) (model.EmergencyEvent, bool) {
	var cancelledAt sql.NullString
	event := model.EmergencyEvent{}
	err := r.db.QueryRow(`
		SELECT id, profile_id, phrase, status, countdown_sec, notify_target, created_at, cancelled_at
		FROM emergency_events
		WHERE id = ?
	`, eventID).Scan(
		&event.ID, &event.ProfileID, &event.Phrase, &event.Status, &event.CountdownSec,
		&event.NotifyTarget, &event.CreatedAt, &cancelledAt,
	)
	if err != nil {
		return model.EmergencyEvent{}, false
	}
	if cancelledAt.Valid {
		event.CancelledAt = cancelledAt.String
	}
	return event, true
}

func (r *SQLiteRepository) routineActions(routineID string) []model.RoutineAction {
	rows, err := r.db.Query(`SELECT device_id, "command", "value" FROM routine_actions WHERE routine_id = ? ORDER BY id`, routineID)
	if err != nil {
		return []model.RoutineAction{}
	}
	defer rows.Close()

	actions := []model.RoutineAction{}
	for rows.Next() {
		action := model.RoutineAction{}
		if err := rows.Scan(&action.DeviceID, &action.Command, &action.Value); err != nil {
			return []model.RoutineAction{}
		}
		actions = append(actions, action)
	}
	return actions
}

func (r *SQLiteRepository) hasApp(profileID string, appID string) bool {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM user_app_layouts WHERE profile_id = ? AND app_id = ?",
		profileID, appID,
	).Scan(&count)
	return err == nil && count == 1
}

func (r *SQLiteRepository) hasDevice(deviceID string) bool {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM devices WHERE id = ?", deviceID).Scan(&count)
	return err == nil && count == 1
}

func (r *SQLiteRepository) sqliteProfilesForID() []storedSQLiteProfile {
	rows, err := r.db.Query("SELECT id, name FROM profiles")
	if err != nil {
		return nil
	}
	defer rows.Close()

	profiles := []storedSQLiteProfile{}
	for rows.Next() {
		profile := storedSQLiteProfile{}
		if err := rows.Scan(&profile.ID, &profile.Name); err != nil {
			return nil
		}
		profiles = append(profiles, profile)
	}
	return profiles
}

func (r *SQLiteRepository) cloneProfileHome(tx *sql.Tx, sourceProfileID string, targetProfileID string) error {
	if _, err := tx.Exec(`
		INSERT INTO user_app_layouts (id, profile_id, app_id, position, pinned)
		SELECT ? || '-' || app_id, ?, app_id, position, pinned
		FROM user_app_layouts
		WHERE profile_id = ?
	`, targetProfileID, targetProfileID, sourceProfileID); err != nil {
		return fmt.Errorf("clone app layout: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO home_cards (id, profile_id, card_type, title, reason, severity)
		SELECT ? || '-' || id, ?, card_type, title, reason, severity
		FROM home_cards
		WHERE profile_id = ?
	`, targetProfileID, targetProfileID, sourceProfileID); err != nil {
		return fmt.Errorf("clone home cards: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO recommendations (id, profile_id, media_content_id, title, category, reason)
		SELECT ? || '-' || id, ?, media_content_id, title, category, reason
		FROM recommendations
		WHERE profile_id = ?
	`, targetProfileID, targetProfileID, sourceProfileID); err != nil {
		return fmt.Errorf("clone recommendations: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO senior_checkins (id, profile_id, status, reason, due_at)
		SELECT ? || '-' || id, ?, status, reason, due_at
		FROM senior_checkins
		WHERE profile_id = ?
	`, targetProfileID, targetProfileID, sourceProfileID); err != nil {
		return fmt.Errorf("clone senior checkins: %w", err)
	}
	return nil
}

type storedSQLiteProfile struct {
	ID   string
	Name string
}

func uniqueSQLiteProfileID(profiles []storedSQLiteProfile, name string) string {
	base := "profile-" + sqliteSlugify(name)
	if base == "profile-" {
		base = "profile-demo"
	}
	used := make(map[string]bool, len(profiles))
	for _, profile := range profiles {
		used[profile.ID] = true
	}
	if !used[base] {
		return base
	}
	for index := 2; ; index++ {
		candidate := fmt.Sprintf("%s-%d", base, index)
		if !used[candidate] {
			return candidate
		}
	}
}

func sqliteSlugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = regexp.MustCompile(`[^a-z0-9가-힣]+`).ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if value == "" {
		return fmt.Sprintf("demo-%d", time.Now().Unix())
	}
	return value
}

func isPin(pin string) bool {
	return regexp.MustCompile(`^\d{4}$`).MatchString(pin)
}

func isProfileMode(mode string) bool {
	return mode == "student" || mode == "parent" || mode == "senior" || mode == "guest"
}

func cleanTags(tags []string) []string {
	cleaned := []string{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			cleaned = append(cleaned, tag)
		}
	}
	return cleaned
}

func normalizeFaceDescriptor(value string) string {
	value = strings.TrimSpace(value)
	if regexp.MustCompile(`^[01]{64}$`).MatchString(value) {
		return value
	}
	return ""
}

func faceDistance(left string, right string) int {
	left = normalizeFaceDescriptor(left)
	right = normalizeFaceDescriptor(right)
	if left == "" || right == "" {
		return 65
	}
	distance := 0
	for index := range left {
		if left[index] != right[index] {
			distance++
		}
	}
	return distance
}

func capturedAt(faceDescriptor string) string {
	if normalizeFaceDescriptor(faceDescriptor) == "" {
		return ""
	}
	return nowKST()
}

type cardSeed struct {
	ProfileID string
	model.HomeCard
}

type checkinSeed struct {
	ProfileID string
	model.SeniorCheckin
}

type recommendationSeed struct {
	ProfileID string
	model.Recommendation
}

func collectApps(fixture seed.Fixture) []model.App {
	appsByID := make(map[string]model.App)
	for _, home := range fixture.Homes {
		for _, app := range home.Apps {
			appsByID[app.ID] = app
		}
	}
	apps := make([]model.App, 0, len(appsByID))
	for _, app := range appsByID {
		apps = append(apps, app)
	}
	sort.Slice(apps, func(i, j int) bool {
		return apps[i].Position < apps[j].Position
	})
	return apps
}

func collectRoutines(fixture seed.Fixture) []model.Routine {
	routinesByID := make(map[string]model.Routine)
	for _, home := range fixture.Homes {
		for _, routine := range home.Routines {
			routinesByID[routine.ID] = routine
		}
	}
	routines := make([]model.Routine, 0, len(routinesByID))
	for _, routine := range routinesByID {
		routines = append(routines, routine)
	}
	sort.Slice(routines, func(i, j int) bool {
		return routines[i].ID < routines[j].ID
	})
	return routines
}

func collectCards(fixture seed.Fixture) []cardSeed {
	cards := []cardSeed{}
	for profileID, home := range fixture.Homes {
		for _, card := range home.Cards {
			card.ID = profileID + "-" + card.ID
			cards = append(cards, cardSeed{ProfileID: profileID, HomeCard: card})
		}
	}
	return cards
}

func collectEvents(fixture seed.Fixture) []model.DeviceEvent {
	eventsByID := make(map[string]model.DeviceEvent)
	for _, home := range fixture.Homes {
		for _, event := range home.DeviceEvents {
			eventsByID[event.ID] = event
		}
	}
	events := make([]model.DeviceEvent, 0, len(eventsByID))
	for _, event := range eventsByID {
		events = append(events, event)
	}
	sort.Slice(events, func(i, j int) bool {
		return events[i].CreatedAt < events[j].CreatedAt
	})
	return events
}

func collectCheckins(fixture seed.Fixture) []checkinSeed {
	checkins := []checkinSeed{}
	for profileID, home := range fixture.Homes {
		for _, checkin := range home.SeniorCheckins {
			checkins = append(checkins, checkinSeed{ProfileID: profileID, SeniorCheckin: checkin})
		}
	}
	return checkins
}

func collectRecommendations(fixture seed.Fixture) []recommendationSeed {
	recommendations := []recommendationSeed{}
	for profileID, home := range fixture.Homes {
		for _, recommendation := range home.Recommendations {
			recommendation.ID = profileID + "-" + recommendation.ID
			recommendations = append(recommendations, recommendationSeed{ProfileID: profileID, Recommendation: recommendation})
		}
	}
	return recommendations
}

func collectAds(fixture seed.Fixture) []model.HomeAd {
	adsByID := make(map[string]model.HomeAd)
	for _, home := range fixture.Homes {
		for _, ad := range home.Ads {
			adsByID[ad.ID] = ad
		}
	}
	ads := make([]model.HomeAd, 0, len(adsByID))
	for _, ad := range adsByID {
		ads = append(ads, ad)
	}
	sort.Slice(ads, func(i, j int) bool {
		return ads[i].ID < ads[j].ID
	})
	return ads
}

func splitTags(tags string) []string {
	if strings.TrimSpace(tags) == "" {
		return []string{}
	}
	parts := strings.Split(tags, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func intToBool(value int) bool {
	return value != 0
}

func sqliteID(prefix string, counter int) string {
	return fmt.Sprintf("%s-%d-%03d", prefix, time.Now().UnixNano(), counter)
}
