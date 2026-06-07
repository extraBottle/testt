package seed

import "github.com/LGE-Univ-Yonsei/2026_yonsei_2/backend/internal/model"

type Fixture struct {
	Profiles []model.Profile
	Homes    map[string]model.HomeResponse
	Devices  []model.Device
}

func NewFixture() Fixture {
	profiles := []model.Profile{
		{ID: "profile-student", Name: "학생", Mode: "student", PreferenceTags: []string{"learning", "music", "sports"}},
		{ID: "profile-parent", Name: "부모", Mode: "parent", PreferenceTags: []string{"news", "drama", "home"}},
		{ID: "profile-guest", Name: "손님", Mode: "guest", PreferenceTags: []string{"public", "popular"}},
		{ID: "profile-senior", Name: "어르신", Mode: "senior", PreferenceTags: []string{"care", "family", "health"}},
	}

	commonApps := []model.App{
		{ID: "app-live-tv", Name: "Live TV", Category: "system", Icon: "tv", Position: 0, Pinned: true},
		{ID: "app-youtube", Name: "YouTube", Category: "media", Icon: "play", Position: 1, Pinned: true},
		{ID: "app-weather", Name: "Weather", Category: "utility", Icon: "cloud", Position: 2, Pinned: true},
		{ID: "app-settings", Name: "Settings", Category: "system", Icon: "settings", Position: 3, Pinned: false},
		{ID: "app-health", Name: "Care Check", Category: "care", Icon: "heart", Position: 4, Pinned: true},
		{ID: "app-gallery", Name: "Family Gallery", Category: "media", Icon: "image", Position: 5, Pinned: false},
	}

	routines := []model.Routine{
		{
			ID: "routine-movie", Name: "영화 모드", TriggerType: "voice", RequiresConfirmation: false,
			Actions: []model.RoutineAction{
				{DeviceID: "device-tv", Command: "pictureMode", Value: "cinema"},
				{DeviceID: "device-air-purifier", Command: "fanMode", Value: "quiet"},
			},
		},
		{
			ID: "routine-guest", Name: "손님 모드", TriggerType: "profile", RequiresConfirmation: false,
			Actions: []model.RoutineAction{
				{DeviceID: "device-tv", Command: "privacyMode", Value: "guest"},
			},
		},
		{
			ID: "routine-care", Name: "안심 확인", TriggerType: "senior_checkin", RequiresConfirmation: true,
			Actions: []model.RoutineAction{
				{DeviceID: "device-tv", Command: "showCheckin", Value: "largeText"},
			},
		},
	}

	devices := []model.Device{
		{ID: "device-tv", Name: "거실 webOS TV", Room: "living_room", Type: "tv", Status: "on", Online: true, Provider: "webos"},
		{ID: "device-air-purifier", Name: "공기청정기", Room: "living_room", Type: "air_purifier", Status: "auto", Online: true, Provider: "mock"},
		{ID: "device-washer", Name: "세탁기", Room: "utility", Type: "washer", Status: "done", Online: true, Provider: "mock"},
	}

	events := []model.DeviceEvent{
		{ID: "event-air-001", DeviceID: "device-air-purifier", Severity: "warning", Message: "공기질이 나쁩니다. 공기청정기 강풍 모드를 추천합니다.", Read: false, CreatedAt: "2026-05-11T09:00:00+09:00"},
		{ID: "event-washer-001", DeviceID: "device-washer", Severity: "info", Message: "세탁이 완료되었습니다.", Read: false, CreatedAt: "2026-05-11T09:10:00+09:00"},
	}

	recommendations := []model.Recommendation{
		{ID: "rec-news-001", Title: "오늘의 헤드라인", Category: "news", Reason: "아침 시간대에 자주 보는 콘텐츠입니다."},
		{ID: "rec-movie-001", Title: "가족 영화 추천", Category: "movie", Reason: "영화 모드 루틴과 함께 보기 좋습니다."},
		{ID: "rec-care-001", Title: "스트레칭 10분", Category: "health", Reason: "어르신 프로필의 건강 관심사에 맞췄습니다."},
	}

	ads := []model.HomeAd{
		{ID: "ad-home-001", Slot: "home_banner", Title: "LG ThinQ 루틴 체험", Brand: "LG", MockOnly: true},
		{ID: "ad-care-001", Slot: "senior_care", Title: "안심 알림 서비스", Brand: "Local Care", MockOnly: true},
	}

	homes := make(map[string]model.HomeResponse, len(profiles))
	for _, profile := range profiles {
		homes[profile.ID] = model.HomeResponse{
			Profile: profile,
			Apps:    append([]model.App(nil), commonApps...),
			Cards: []model.HomeCard{
				{ID: "card-why-home", Type: "explanation", Title: "Why This Home", Reason: profile.Name + " 프로필에 맞춰 앱과 알림을 정렬했습니다.", Severity: "info"},
				{ID: "card-air", Type: "device", Title: "공기질 주의", Reason: "거실 공기질 이벤트가 감지되었습니다.", Severity: "warning"},
			},
			Devices:         append([]model.Device(nil), devices...),
			Routines:        append([]model.Routine(nil), routines...),
			DeviceEvents:    append([]model.DeviceEvent(nil), events...),
			SeniorCheckins:  []model.SeniorCheckin{},
			Recommendations: append([]model.Recommendation(nil), recommendations...),
			Ads:             append([]model.HomeAd(nil), ads...),
		}
	}

	seniorHome := homes["profile-senior"]
	seniorHome.SeniorCheckins = []model.SeniorCheckin{
		{ID: "checkin-morning", Status: "pending", Reason: "오전 안부 확인이 필요합니다.", DueAt: "2026-05-11T10:00:00+09:00"},
	}
	seniorHome.Cards = append(seniorHome.Cards, model.HomeCard{
		ID:       "card-medicine",
		Type:     "senior_care",
		Title:    "약 드실 시간이에요",
		Reason:   "어르신 프로필의 오전 복약 일정입니다.",
		Severity: "info",
	})
	homes["profile-senior"] = seniorHome

	return Fixture{
		Profiles: profiles,
		Homes:    homes,
		Devices:  devices,
	}
}
