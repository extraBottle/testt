package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"
)

const (
	defaultPin      = "0000"
	faceMatchRadius = 10
)

var (
	errInvalidProfile = errors.New("invalid profile")
	errInvalidPin     = errors.New("invalid pin")
	errProfileMissing = errors.New("profile missing")
)

type ProfileStore struct {
	dir      string
	filePath string
	mu       sync.Mutex
}

type storedProfile struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Mode           string   `json:"mode"`
	PreferenceTags []string `json:"preferenceTags"`
	Pin            string   `json:"pin"`
	Face           *faceMap `json:"face,omitempty"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
}

type faceMap struct {
	Descriptor string `json:"descriptor"`
	ImagePath  string `json:"imagePath,omitempty"`
	CapturedAt string `json:"capturedAt"`
}

type profileStoreFile struct {
	Profiles []storedProfile `json:"profiles"`
}

func NewProfileStore(dir string, seededProfiles []model.Profile) (*ProfileStore, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = filepath.Join("data", "profiles")
	}
	store := &ProfileStore{
		dir:      dir,
		filePath: filepath.Join(dir, "profiles.json"),
	}
	if err := os.MkdirAll(filepath.Join(dir, "faces"), 0o755); err != nil {
		return nil, fmt.Errorf("create profile storage: %w", err)
	}
	if _, err := os.Stat(store.filePath); errors.Is(err, os.ErrNotExist) {
		now := nowKST()
		profiles := make([]storedProfile, 0, len(seededProfiles))
		for _, profile := range seededProfiles {
			profiles = append(profiles, storedProfile{
				ID:             profile.ID,
				Name:           profile.Name,
				Mode:           profile.Mode,
				PreferenceTags: append([]string(nil), profile.PreferenceTags...),
				Pin:            defaultPin,
				CreatedAt:      now,
				UpdatedAt:      now,
			})
		}
		if err := store.save(profileStoreFile{Profiles: profiles}); err != nil {
			return nil, err
		}
	}
	return store, nil
}

func (s *ProfileStore) Profiles() []model.Profile {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return []model.Profile{}
	}
	profiles := make([]model.Profile, 0, len(data.Profiles))
	for _, profile := range data.Profiles {
		profiles = append(profiles, profile.toPublic())
	}
	sort.Slice(profiles, func(i, j int) bool {
		return profiles[i].ID < profiles[j].ID
	})
	return profiles
}

func (s *ProfileStore) Create(input model.ProfileRequest) (model.Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	profile, err := buildStoredProfile(input, "")
	if err != nil {
		return model.Profile{}, err
	}
	data, err := s.load()
	if err != nil {
		return model.Profile{}, err
	}
	profile.ID = uniqueProfileID(data.Profiles, profile.Name)
	if err := s.attachFace(&profile, input.FaceDescriptor, input.FaceImage); err != nil {
		return model.Profile{}, err
	}
	data.Profiles = append(data.Profiles, profile)
	if err := s.save(data); err != nil {
		return model.Profile{}, err
	}
	return profile.toPublic(), nil
}

func (s *ProfileStore) CreateProfile(input model.ProfileRequest) (model.Profile, error) {
	return s.Create(input)
}

func (s *ProfileStore) Update(profileID string, input model.ProfileRequest) (model.Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	profileID = strings.TrimSpace(profileID)
	data, err := s.load()
	if err != nil {
		return model.Profile{}, err
	}
	for index := range data.Profiles {
		if data.Profiles[index].ID != profileID {
			continue
		}
		updated, err := buildStoredProfile(input, profileID)
		if err != nil {
			return model.Profile{}, err
		}
		updated.CreatedAt = data.Profiles[index].CreatedAt
		updated.Face = data.Profiles[index].Face
		if strings.TrimSpace(input.FaceDescriptor) != "" {
			if err := s.attachFace(&updated, input.FaceDescriptor, input.FaceImage); err != nil {
				return model.Profile{}, err
			}
		}
		data.Profiles[index] = updated
		if err := s.save(data); err != nil {
			return model.Profile{}, err
		}
		return updated.toPublic(), nil
	}
	return model.Profile{}, errProfileMissing
}

func (s *ProfileStore) UpdateProfile(profileID string, input model.ProfileRequest) (model.Profile, error) {
	return s.Update(profileID, input)
}

func (s *ProfileStore) Login(profileID string, pin string, faceDescriptor string) (model.Profile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	profile, ok := s.findLocked(profileID)
	if !ok {
		return model.Profile{}, false
	}
	if strings.TrimSpace(faceDescriptor) != "" && profile.Face != nil && faceDistance(faceDescriptor, profile.Face.Descriptor) <= faceMatchRadius {
		return profile.toPublic(), true
	}
	if strings.TrimSpace(pin) == profile.Pin {
		return profile.toPublic(), true
	}
	return model.Profile{}, false
}

func (s *ProfileStore) AuthenticateProfile(profileID string, pin string, faceDescriptor string) (model.Profile, bool) {
	return s.Login(profileID, pin, faceDescriptor)
}

func (s *ProfileStore) LoginByFace(faceDescriptor string) (model.Profile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	faceDescriptor = strings.TrimSpace(faceDescriptor)
	if faceDescriptor == "" {
		return model.Profile{}, false
	}
	data, err := s.load()
	if err != nil {
		return model.Profile{}, false
	}
	var best *storedProfile
	bestDistance := 65
	for index := range data.Profiles {
		profile := &data.Profiles[index]
		if profile.Face == nil {
			continue
		}
		distance := faceDistance(faceDescriptor, profile.Face.Descriptor)
		if distance < bestDistance {
			best = profile
			bestDistance = distance
		}
	}
	if best == nil || bestDistance > faceMatchRadius {
		return model.Profile{}, false
	}
	return best.toPublic(), true
}

func (s *ProfileStore) HasProfile(profileID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.findLocked(profileID)
	return ok
}

func (s *ProfileStore) findLocked(profileID string) (storedProfile, bool) {
	data, err := s.load()
	if err != nil {
		return storedProfile{}, false
	}
	for _, profile := range data.Profiles {
		if profile.ID == profileID {
			return profile, true
		}
	}
	return storedProfile{}, false
}

func (s *ProfileStore) attachFace(profile *storedProfile, descriptor string, faceImage string) error {
	descriptor = normalizeFaceDescriptor(descriptor)
	if descriptor == "" {
		return nil
	}
	face := &faceMap{
		Descriptor: descriptor,
		CapturedAt: nowKST(),
	}
	imageBytes, imageExt, err := decodeDataURL(faceImage)
	if err != nil {
		return err
	}
	if len(imageBytes) > 0 {
		imageName := profile.ID + imageExt
		imagePath := filepath.Join(s.dir, "faces", imageName)
		if err := os.WriteFile(imagePath, imageBytes, 0o644); err != nil {
			return fmt.Errorf("write face image: %w", err)
		}
		face.ImagePath = imagePath
	}
	profile.Face = face
	return nil
}

func (s *ProfileStore) load() (profileStoreFile, error) {
	raw, err := os.ReadFile(s.filePath)
	if err != nil {
		return profileStoreFile{}, fmt.Errorf("read profile store: %w", err)
	}
	data := profileStoreFile{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return profileStoreFile{}, fmt.Errorf("decode profile store: %w", err)
	}
	return data, nil
}

func (s *ProfileStore) save(data profileStoreFile) error {
	sort.Slice(data.Profiles, func(i, j int) bool {
		return data.Profiles[i].ID < data.Profiles[j].ID
	})
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode profile store: %w", err)
	}
	if err := os.WriteFile(s.filePath, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("write profile store: %w", err)
	}
	return nil
}

func buildStoredProfile(input model.ProfileRequest, existingID string) (storedProfile, error) {
	name := strings.TrimSpace(input.Name)
	mode := strings.TrimSpace(input.Mode)
	pin := strings.TrimSpace(input.Pin)
	if name == "" || !isProfileMode(mode) {
		return storedProfile{}, errInvalidProfile
	}
	if !isPin(pin) {
		return storedProfile{}, errInvalidPin
	}
	now := nowKST()
	return storedProfile{
		ID:             strings.TrimSpace(existingID),
		Name:           name,
		Mode:           mode,
		PreferenceTags: cleanTags(input.PreferenceTags),
		Pin:            pin,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

func (p storedProfile) toPublic() model.Profile {
	return model.Profile{
		ID:             p.ID,
		Name:           p.Name,
		Mode:           p.Mode,
		PreferenceTags: append([]string(nil), p.PreferenceTags...),
		HasFace:        p.Face != nil && p.Face.Descriptor != "",
	}
}

func uniqueProfileID(profiles []storedProfile, name string) string {
	base := "profile-" + slugify(name)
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

func slugify(value string) string {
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

func decodeDataURL(value string) ([]byte, string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, "", nil
	}
	parts := strings.SplitN(value, ",", 2)
	if len(parts) != 2 || !strings.HasPrefix(parts[0], "data:image/") {
		return nil, "", errInvalidProfile
	}
	extension := ".jpg"
	if strings.Contains(parts[0], "png") {
		extension = ".png"
	}
	raw, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, "", errInvalidProfile
	}
	return raw, extension, nil
}
