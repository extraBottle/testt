import type {
  DeviceEvent,
  EmergencyEvent,
  GuardianNotification,
  HomeApp,
  HomeData,
  LoginResult,
  Profile,
  ProfileFormPayload,
  RealtimeSession,
  RoutineRun,
  SeniorCheckin,
  VoiceCommandResult
} from '../types/home';
import {getApiBaseUrl} from '../config';

type Envelope<T> = {
  success: boolean;
  data: T;
  error: null | {
    code: string;
    message: string;
  };
};

export async function fetchHome(profileId: string): Promise<HomeData> {
  return request<HomeData>(`/profiles/me/home?profileId=${encodeURIComponent(profileId)}`);
}

export async function fetchProfiles(): Promise<{profiles: HomeData['profile'][]}> {
  return request<{profiles: HomeData['profile'][]}>('/profiles');
}

export async function createProfile(payload: ProfileFormPayload): Promise<Profile> {
  return request<Profile>('/profiles', {
    method: 'POST',
    body: JSON.stringify(payload)
  });
}

export async function updateProfile(profileId: string, payload: ProfileFormPayload): Promise<Profile> {
  return request<Profile>(`/profiles/${encodeURIComponent(profileId)}`, {
    method: 'PATCH',
    body: JSON.stringify(payload)
  });
}

export async function loginProfile(profileId: string, pin: string): Promise<LoginResult> {
  return request<LoginResult>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({profileId, pin})
  });
}

export async function loginProfileByFace(faceDescriptor: string): Promise<LoginResult> {
  return request<LoginResult>('/auth/face-login', {
    method: 'POST',
    body: JSON.stringify({faceDescriptor})
  });
}

export async function updateAppOrder(profileId: string, appIds: string[]): Promise<HomeApp[]> {
  const data = await request<{apps: HomeApp[]}>(`/profiles/me/apps/order?profileId=${encodeURIComponent(profileId)}`, {
    method: 'PATCH',
    body: JSON.stringify({appIds})
  });
  return data.apps;
}

export async function launchApp(profileId: string, appId: string): Promise<void> {
  await request(`/apps/${encodeURIComponent(appId)}/launch?profileId=${encodeURIComponent(profileId)}`, {
    method: 'POST'
  });
}

export async function markDeviceEventRead(eventId: string): Promise<DeviceEvent> {
  return request<DeviceEvent>(`/devices/events/${encodeURIComponent(eventId)}/read`, {
    method: 'PATCH'
  });
}

export async function runRoutine(profileId: string, routineId: string): Promise<RoutineRun> {
  return request<RoutineRun>(`/routines/${encodeURIComponent(routineId)}/run?profileId=${encodeURIComponent(profileId)}`, {
    method: 'POST'
  });
}

export async function parseVoiceCommand(profileId: string, transcript: string): Promise<VoiceCommandResult> {
  return request<VoiceCommandResult>('/voice/commands', {
    method: 'POST',
    body: JSON.stringify({
      profileId,
      source: 'push_to_talk_mock',
      transcript
    })
  });
}

export async function prepareRealtimeSession(profileId: string, purpose: string): Promise<RealtimeSession> {
  return request<RealtimeSession>('/voice/realtime/session', {
    method: 'POST',
    body: JSON.stringify({
      profileId,
      purpose
    })
  });
}

export async function respondSeniorCheckin(
  profileId: string,
  checkinId: string,
  status: string
): Promise<SeniorCheckin> {
  return request<SeniorCheckin>(
    `/senior/checkins/${encodeURIComponent(checkinId)}/respond?profileId=${encodeURIComponent(profileId)}`,
    {
      method: 'POST',
      body: JSON.stringify({status})
    }
  );
}

export async function createEmergencyEvent(profileId: string, phrase: string): Promise<EmergencyEvent> {
  return request<EmergencyEvent>('/emergency/events', {
    method: 'POST',
    body: JSON.stringify({profileId, phrase})
  });
}

export async function cancelEmergencyEvent(eventId: string): Promise<EmergencyEvent> {
  return request<EmergencyEvent>(`/emergency/events/${encodeURIComponent(eventId)}/cancel`, {
    method: 'POST'
  });
}

export async function sendGuardianNotification(
  profileId: string,
  emergencyEventId: string,
  message: string
): Promise<GuardianNotification> {
  return request<GuardianNotification>('/notifications/guardian/mock', {
    method: 'POST',
    body: JSON.stringify({
      profileId,
      emergencyEventId,
      message
    })
  });
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const apiBaseUrl = getApiBaseUrl();
  const response = await fetch(`${apiBaseUrl}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...init.headers
    }
  });
  const envelope = (await response.json()) as Envelope<T>;
  if (!response.ok || !envelope.success) {
    throw new Error(envelope.error?.message ?? 'Failed to call Home Hub API.');
  }
  return envelope.data;
}
