package model

type Profile struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Mode           string   `json:"mode"`
	PreferenceTags []string `json:"preferenceTags"`
	HasFace        bool     `json:"hasFace"`
}

type LoginRequest struct {
	ProfileID      string `json:"profileId"`
	Pin            string `json:"pin"`
	FaceDescriptor string `json:"faceDescriptor"`
}

type LoginResponse struct {
	Token   string  `json:"token"`
	Profile Profile `json:"profile"`
}

type ProfileRequest struct {
	Name           string   `json:"name"`
	Mode           string   `json:"mode"`
	Pin            string   `json:"pin"`
	PreferenceTags []string `json:"preferenceTags"`
	FaceDescriptor string   `json:"faceDescriptor"`
	FaceImage      string   `json:"faceImage"`
}

type FaceLoginRequest struct {
	FaceDescriptor string `json:"faceDescriptor"`
}

type App struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Icon     string `json:"icon"`
	Position int    `json:"position"`
	Pinned   bool   `json:"pinned"`
}

type AppOrderRequest struct {
	AppIDs []string `json:"appIds"`
}

type AppLaunch struct {
	ID        string `json:"id"`
	AppID     string `json:"appId"`
	ProfileID string `json:"profileId"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

type HomeCard struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Reason   string `json:"reason"`
	Severity string `json:"severity"`
}

type Device struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Room     string `json:"room"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Online   bool   `json:"online"`
	Provider string `json:"provider"`
}

type CreateDeviceEventRequest struct {
	DeviceID string `json:"deviceId"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type Routine struct {
	ID                   string          `json:"id"`
	Name                 string          `json:"name"`
	TriggerType          string          `json:"triggerType"`
	RequiresConfirmation bool            `json:"requiresConfirmation"`
	Actions              []RoutineAction `json:"actions"`
}

type RoutineAction struct {
	DeviceID string `json:"deviceId"`
	Command  string `json:"command"`
	Value    string `json:"value"`
}

type RoutineRun struct {
	ID        string          `json:"id"`
	RoutineID string          `json:"routineId"`
	Status    string          `json:"status"`
	Actions   []RoutineAction `json:"actions"`
	CreatedAt string          `json:"createdAt"`
}

type DeviceEvent struct {
	ID        string `json:"id"`
	DeviceID  string `json:"deviceId"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
	Read      bool   `json:"read"`
	CreatedAt string `json:"createdAt"`
}

type VoiceCommandRequest struct {
	ProfileID  string `json:"profileId"`
	Transcript string `json:"transcript"`
	Source     string `json:"source"`
}

type VoiceCommandResponse struct {
	Intent               string            `json:"intent"`
	Slots                map[string]string `json:"slots"`
	Confidence           float64           `json:"confidence"`
	Source               string            `json:"source"`
	RequiresConfirmation bool              `json:"requiresConfirmation"`
}

type RealtimeSessionRequest struct {
	ProfileID string `json:"profileId"`
	Purpose   string `json:"purpose"`
}

type RealtimeSessionResponse struct {
	Mode         string `json:"mode"`
	Enabled      bool   `json:"enabled"`
	Model        string `json:"model"`
	Voice        string `json:"voice,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	ExpiresAt    int64  `json:"expiresAt,omitempty"`
	WebRTCURL    string `json:"webRtcUrl,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

type SeniorCheckin struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason"`
	DueAt  string `json:"dueAt"`
}

type RespondSeniorCheckinRequest struct {
	Status string `json:"status"`
}

type EmergencyEventRequest struct {
	ProfileID string `json:"profileId"`
	Phrase    string `json:"phrase"`
}

type EmergencyEvent struct {
	ID           string `json:"id"`
	ProfileID    string `json:"profileId"`
	Phrase       string `json:"phrase"`
	Status       string `json:"status"`
	CountdownSec int    `json:"countdownSec"`
	NotifyTarget string `json:"notifyTarget"`
	CreatedAt    string `json:"createdAt"`
	CancelledAt  string `json:"cancelledAt,omitempty"`
}

type GuardianNotificationRequest struct {
	ProfileID        string `json:"profileId"`
	EmergencyEventID string `json:"emergencyEventId"`
	Message          string `json:"message"`
}

type GuardianNotification struct {
	ID               string `json:"id"`
	ProfileID        string `json:"profileId"`
	EmergencyEventID string `json:"emergencyEventId"`
	Status           string `json:"status"`
	Target           string `json:"target"`
	Message          string `json:"message"`
	CreatedAt        string `json:"createdAt"`
}

type Recommendation struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Reason   string `json:"reason"`
}

type HomeAd struct {
	ID       string `json:"id"`
	Slot     string `json:"slot"`
	Title    string `json:"title"`
	Brand    string `json:"brand"`
	MockOnly bool   `json:"mockOnly"`
}

type HomeResponse struct {
	Profile         Profile          `json:"profile"`
	Apps            []App            `json:"apps"`
	Cards           []HomeCard       `json:"cards"`
	Devices         []Device         `json:"devices"`
	Routines        []Routine        `json:"routines"`
	DeviceEvents    []DeviceEvent    `json:"deviceEvents"`
	SeniorCheckins  []SeniorCheckin  `json:"seniorCheckins"`
	Recommendations []Recommendation `json:"recommendations"`
	Ads             []HomeAd         `json:"ads"`
}
