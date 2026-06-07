export type Profile = {
  id: string;
  name: string;
  mode: string;
  preferenceTags: string[];
  hasFace: boolean;
};

export type ProfileFormPayload = {
  name: string;
  mode: string;
  pin: string;
  preferenceTags: string[];
  faceDescriptor?: string;
  faceImage?: string;
};

export type LoginResult = {
  token: string;
  profile: Profile;
};

export type HomeApp = {
  id: string;
  launchId?: string;
  name: string;
  category: string;
  icon: string;
  iconUrl?: string;
  position: number;
  pinned: boolean;
  source?: 'mock' | 'webos';
};

export type HomeCard = {
  id: string;
  type: string;
  title: string;
  reason: string;
  severity: string;
};

export type Device = {
  id: string;
  name: string;
  room: string;
  type: string;
  status: string;
  online: boolean;
  provider: string;
};

export type Routine = {
  id: string;
  name: string;
  triggerType: string;
  requiresConfirmation: boolean;
  actions: RoutineAction[];
};

export type RoutineAction = {
  deviceId: string;
  command: string;
  value: string;
};

export type RoutineRun = {
  id: string;
  routineId: string;
  status: string;
  actions: RoutineAction[];
  createdAt: string;
};

export type DeviceEvent = {
  id: string;
  deviceId: string;
  severity: string;
  message: string;
  read: boolean;
  createdAt: string;
};

export type SeniorCheckin = {
  id: string;
  status: string;
  reason: string;
  dueAt: string;
};

export type VoiceCommandResult = {
  intent: string;
  slots: Record<string, string>;
  confidence: number;
  source: string;
  requiresConfirmation: boolean;
};

export type RealtimeSession = {
  mode: string;
  enabled: boolean;
  model: string;
  voice?: string;
  clientSecret?: string;
  expiresAt?: number;
  webRtcUrl?: string;
  reason?: string;
};

export type EmergencyEvent = {
  id: string;
  profileId: string;
  phrase: string;
  status: string;
  countdownSec: number;
  notifyTarget: string;
  createdAt: string;
  cancelledAt?: string;
};

export type GuardianNotification = {
  id: string;
  profileId: string;
  emergencyEventId: string;
  status: string;
  target: string;
  message: string;
  createdAt: string;
};

export type Recommendation = {
  id: string;
  title: string;
  category: string;
  reason: string;
};

export type HomeAd = {
  id: string;
  slot: string;
  title: string;
  brand: string;
  mockOnly: boolean;
};

export type HomeData = {
  profile: Profile;
  apps: HomeApp[];
  cards: HomeCard[];
  devices: Device[];
  routines: Routine[];
  deviceEvents: DeviceEvent[];
  seniorCheckins: SeniorCheckin[];
  recommendations: Recommendation[];
  ads: HomeAd[];
};
