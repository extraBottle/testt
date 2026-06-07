package main

import (
	"errors"
	"testing"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

type cloneCall struct {
	ProfileID string
	Mode      string
}

type spyCloner struct {
	calls []cloneCall
	err   error
}

func (s *spyCloner) CloneProfileHome(profileID string, mode string) error {
	s.calls = append(s.calls, cloneCall{ProfileID: profileID, Mode: mode})
	return s.err
}

type stubProfileManager struct {
	profiles []model.Profile
}

func (s *stubProfileManager) Profiles() []model.Profile {
	return append([]model.Profile(nil), s.profiles...)
}

func (s *stubProfileManager) CreateProfile(model.ProfileRequest) (model.Profile, error) {
	return model.Profile{}, errors.New("not used")
}

func (s *stubProfileManager) UpdateProfile(string, model.ProfileRequest) (model.Profile, error) {
	return model.Profile{}, errors.New("not used")
}

func (s *stubProfileManager) AuthenticateProfile(string, string, string) (model.Profile, bool) {
	return model.Profile{}, false
}

func (s *stubProfileManager) LoginByFace(string) (model.Profile, bool) {
	return model.Profile{}, false
}

func (s *stubProfileManager) HasProfile(string) bool {
	return false
}

func TestBootstrapMemoryHomesSkipsSeedProfiles(t *testing.T) {
	cloner := &spyCloner{}
	manager := &stubProfileManager{
		profiles: []model.Profile{
			{ID: "profile-student", Mode: "student"},
			{ID: "profile-parent", Mode: "parent"},
			{ID: "profile-guest", Mode: "guest"},
			{ID: "profile-senior", Mode: "senior"},
		},
	}

	bootstrapMemoryHomes(cloner, manager)

	if len(cloner.calls) != 0 {
		t.Fatalf("expected zero clone calls for seed-only manager, got %+v", cloner.calls)
	}
}

func TestBootstrapMemoryHomesHydratesNonSeedProfiles(t *testing.T) {
	cloner := &spyCloner{}
	manager := &stubProfileManager{
		profiles: []model.Profile{
			{ID: "profile-student", Mode: "student"},
			{ID: "profile-demo-guest", Mode: "guest"},
			{ID: "profile-demo-senior", Mode: "senior"},
		},
	}

	bootstrapMemoryHomes(cloner, manager)

	if len(cloner.calls) != 2 {
		t.Fatalf("expected 2 clone calls (non-seed only), got %d: %+v", len(cloner.calls), cloner.calls)
	}
	if cloner.calls[0].ProfileID != "profile-demo-guest" || cloner.calls[0].Mode != "guest" {
		t.Fatalf("expected first call for demo-guest, got %+v", cloner.calls[0])
	}
	if cloner.calls[1].ProfileID != "profile-demo-senior" || cloner.calls[1].Mode != "senior" {
		t.Fatalf("expected second call for demo-senior, got %+v", cloner.calls[1])
	}
}

func TestBootstrapMemoryHomesContinuesOnClonerError(t *testing.T) {
	cloner := &spyCloner{err: errors.New("forced failure")}
	manager := &stubProfileManager{
		profiles: []model.Profile{
			{ID: "profile-first-fail", Mode: "guest"},
			{ID: "profile-second-fail", Mode: "senior"},
		},
	}

	bootstrapMemoryHomes(cloner, manager)

	if len(cloner.calls) != 2 {
		t.Fatalf("expected both non-seed profiles attempted despite errors, got %d", len(cloner.calls))
	}
}
