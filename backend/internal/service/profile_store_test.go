package service

import (
	"testing"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/seed"
)

func TestProfileStoreCreatesPlainPinProfileAndAuthenticates(t *testing.T) {
	store, err := NewProfileStore(t.TempDir(), seed.NewFixture().Profiles)
	if err != nil {
		t.Fatalf("create profile store: %v", err)
	}

	profile, err := store.Create(model.ProfileRequest{
		Name:           "발표 게스트",
		Mode:           "guest",
		Pin:            "1234",
		PreferenceTags: []string{"guest"},
		FaceDescriptor: "1111000011110000111100001111000011110000111100001111000011110000",
	})
	if err != nil {
		t.Fatalf("create profile: %v", err)
	}
	if !profile.HasFace {
		t.Fatalf("expected face registration flag")
	}

	pinProfile, ok := store.Login(profile.ID, "1234", "")
	if !ok || pinProfile.ID != profile.ID {
		t.Fatalf("expected pin login to resolve profile, got %+v ok=%v", pinProfile, ok)
	}

	faceProfile, ok := store.LoginByFace("1111000011110000111100001111000011110000111100001111000011110000")
	if !ok || faceProfile.ID != profile.ID {
		t.Fatalf("expected face login to resolve profile, got %+v ok=%v", faceProfile, ok)
	}

	if _, ok := store.Login(profile.ID, "9999", ""); ok {
		t.Fatalf("expected wrong pin to fail")
	}
}
