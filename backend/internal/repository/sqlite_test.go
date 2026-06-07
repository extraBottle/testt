package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/seed"
	sqlitestorage "github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/storage/sqlite"
)

func TestSQLiteRepositoryReturnsSeededHome(t *testing.T) {
	repo := newTestSQLiteRepository(t)

	home, ok := repo.Home("profile-senior")
	if !ok {
		t.Fatalf("expected seeded senior home")
	}
	if home.Profile.ID != "profile-senior" {
		t.Fatalf("expected senior profile, got %q", home.Profile.ID)
	}
	if len(home.Apps) == 0 || len(home.Devices) == 0 || len(home.Routines) == 0 {
		t.Fatalf("expected seeded apps, devices, and routines")
	}
	if len(home.SeniorCheckins) != 1 {
		t.Fatalf("expected one senior checkin, got %d", len(home.SeniorCheckins))
	}
}

func TestSQLiteRepositoryPersistsMutableDemoState(t *testing.T) {
	repo := newTestSQLiteRepository(t)

	apps, ok := repo.Apps("profile-student")
	if !ok || len(apps) < 2 {
		t.Fatalf("expected seeded student apps")
	}
	reordered := make([]string, 0, len(apps))
	for index := len(apps) - 1; index >= 0; index-- {
		reordered = append(reordered, apps[index].ID)
	}
	updatedApps, ok := repo.UpdateAppOrder("profile-student", reordered)
	if !ok {
		t.Fatalf("expected app order update to succeed")
	}
	if updatedApps[0].ID != reordered[0] || updatedApps[0].Position != 0 {
		t.Fatalf("expected reordered first app, got %+v", updatedApps[0])
	}

	event, ok := repo.CreateDeviceEvent(model.CreateDeviceEventRequest{
		DeviceID: "device-tv",
		Severity: "info",
		Message:  "테스트 이벤트",
	})
	if !ok {
		t.Fatalf("expected device event creation to succeed")
	}
	readEvent, ok := repo.MarkDeviceEventRead(event.ID)
	if !ok || !readEvent.Read {
		t.Fatalf("expected event to be marked read, got %+v", readEvent)
	}

	var actionCount int
	if err := repo.db.QueryRow("SELECT COUNT(*) FROM routine_actions").Scan(&actionCount); err != nil {
		t.Fatalf("count routine actions: %v", err)
	}
	if err := repo.db.QueryRow("SELECT COUNT(*) FROM routine_actions WHERE routine_id = 'routine-movie'").Scan(&actionCount); err != nil {
		t.Fatalf("count movie routine actions: %v", err)
	}
	if actionCount == 0 {
		t.Fatalf("expected seeded movie routine actions")
	}

	run, ok := repo.RunRoutine("profile-student", "routine-movie")
	if !ok || run.Status != "completed_mock" || len(run.Actions) == 0 {
		t.Fatalf("expected routine run, got %+v", run)
	}

	emergency, ok := repo.CreateEmergencyEvent(model.EmergencyEventRequest{
		ProfileID: "profile-senior",
		Phrase:    "119 불러줘",
	})
	if !ok || emergency.Status != "pending" {
		t.Fatalf("expected pending emergency event, got %+v", emergency)
	}
	cancelled, ok := repo.CancelEmergencyEvent(emergency.ID)
	if !ok || cancelled.Status != "cancelled" {
		t.Fatalf("expected cancelled emergency event, got %+v", cancelled)
	}
}

func TestSQLiteRepositoryManagesProfilesWithCredentials(t *testing.T) {
	repo := newTestSQLiteRepository(t)
	faceDescriptor := "1111000011110000111100001111000011110000111100001111000011110000"

	profile, err := repo.CreateProfile(model.ProfileRequest{
		Name:           "발표 게스트",
		Mode:           "guest",
		Pin:            "1234",
		PreferenceTags: []string{"guest", "demo"},
		FaceDescriptor: faceDescriptor,
	})
	if err != nil {
		t.Fatalf("create profile: %v", err)
	}
	if profile.ID == "" || !profile.HasFace {
		t.Fatalf("expected created face profile, got %+v", profile)
	}

	home, ok := repo.Home(profile.ID)
	if !ok || len(home.Apps) == 0 || len(home.Cards) == 0 {
		t.Fatalf("expected cloned home data for created profile, got %+v ok=%v", home, ok)
	}

	pinProfile, ok := repo.AuthenticateProfile(profile.ID, "1234", "")
	if !ok || pinProfile.ID != profile.ID {
		t.Fatalf("expected PIN auth profile, got %+v ok=%v", pinProfile, ok)
	}

	faceProfile, ok := repo.LoginByFace(faceDescriptor)
	if !ok || faceProfile.ID != profile.ID {
		t.Fatalf("expected face auth profile, got %+v ok=%v", faceProfile, ok)
	}
}

func newTestSQLiteRepository(t *testing.T) *SQLiteRepository {
	t.Helper()

	db, err := sqlitestorage.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	migrationPath := filepath.Join("..", "..", "migrations", "001_initial_schema.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if err := sqlitestorage.Migrate(db, string(migration)); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	repo := NewSQLiteRepository(db)
	if err := repo.SeedIfEmpty(seed.NewFixture()); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}
	return repo
}
