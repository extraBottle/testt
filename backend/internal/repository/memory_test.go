package repository

import (
	"testing"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

func TestCloneProfileHomeIsIdempotent(t *testing.T) {
	repo := NewMemoryRepository()

	if err := repo.CloneProfileHome("profile-student", "student"); err != nil {
		t.Fatalf("clone existing profile: %v", err)
	}

	apps, ok := repo.Apps("profile-student")
	if !ok || len(apps) == 0 {
		t.Fatalf("expected seeded apps preserved, got ok=%v len=%d", ok, len(apps))
	}
}

func TestCloneProfileHomeSeniorIncludesCheckins(t *testing.T) {
	repo := NewMemoryRepository()

	if err := repo.CloneProfileHome("profile-new-senior", "senior"); err != nil {
		t.Fatalf("clone senior: %v", err)
	}
	checkins, ok := repo.SeniorCheckins("profile-new-senior")
	if !ok {
		t.Fatalf("expected senior checkins lookup to succeed")
	}
	if len(checkins) == 0 {
		t.Fatalf("expected at least one senior checkin from template")
	}
}

func TestCloneProfileHomeGuestTemplate(t *testing.T) {
	repo := NewMemoryRepository()

	if err := repo.CloneProfileHome("profile-new-guest", "guest"); err != nil {
		t.Fatalf("clone guest: %v", err)
	}
	apps, ok := repo.Apps("profile-new-guest")
	if !ok || len(apps) == 0 {
		t.Fatalf("expected guest apps available, got ok=%v len=%d", ok, len(apps))
	}
	checkins, _ := repo.SeniorCheckins("profile-new-guest")
	if len(checkins) != 0 {
		t.Fatalf("expected zero senior checkins for guest, got %d", len(checkins))
	}
}

func TestCloneProfileHomeUnknownModeFallsBackToGuest(t *testing.T) {
	repo := NewMemoryRepository()

	if err := repo.CloneProfileHome("profile-new-weird", "wizard"); err != nil {
		t.Fatalf("clone unknown mode: %v", err)
	}
	apps, ok := repo.Apps("profile-new-weird")
	if !ok || len(apps) == 0 {
		t.Fatalf("expected guest fallback apps, got ok=%v len=%d", ok, len(apps))
	}
}

func TestCloneProfileHomeDeepCopiesApps(t *testing.T) {
	repo := NewMemoryRepository()

	if err := repo.CloneProfileHome("profile-new-copy", "student"); err != nil {
		t.Fatalf("clone: %v", err)
	}

	apps, _ := repo.Apps("profile-new-copy")
	if len(apps) == 0 {
		t.Fatalf("expected apps")
	}
	originalFirstID := apps[0].ID

	reordered := make([]string, 0, len(apps))
	for index := len(apps) - 1; index >= 0; index-- {
		reordered = append(reordered, apps[index].ID)
	}
	if _, ok := repo.UpdateAppOrder("profile-new-copy", reordered); !ok {
		t.Fatalf("expected reorder on cloned profile to succeed")
	}

	studentApps, _ := repo.Apps("profile-student")
	if len(studentApps) == 0 || studentApps[0].ID != originalFirstID {
		t.Fatalf("expected template student order untouched, first=%v", studentApps[0].ID)
	}
}

func TestCloneProfileHomeAllowsSubsequentMutations(t *testing.T) {
	repo := NewMemoryRepository()
	if err := repo.CloneProfileHome("profile-mutator", "student"); err != nil {
		t.Fatalf("clone: %v", err)
	}

	if _, ok := repo.LaunchApp("profile-mutator", "app-live-tv"); !ok {
		t.Fatalf("expected launch on cloned profile to succeed")
	}
	if _, ok := repo.RunRoutine("profile-mutator", "routine-movie"); !ok {
		t.Fatalf("expected routine run on cloned profile to succeed")
	}

	emergency, ok := repo.CreateEmergencyEvent(model.EmergencyEventRequest{
		ProfileID: "profile-mutator",
		Phrase:    "테스트",
	})
	if !ok || emergency.Status != "pending" {
		t.Fatalf("expected emergency event on cloned profile, got ok=%v ev=%+v", ok, emergency)
	}
}
