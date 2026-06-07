import type {ProfileFormPayload} from '../types/home';
import {isLunaServiceAvailable, requestLuna} from './webosLuna';

const profileKind = 'com.yonsei.contextaware.homehub.profile:1';
const databaseService = 'luna://com.palm.db';
const cameraService = 'luna://com.webos.service.camera';

type CameraListResponse = {
  returnValue?: boolean;
  deviceList?: CameraDevice[];
  devices?: CameraDevice[];
};

type CameraDevice = {
  uri?: string;
  deviceUri?: string;
  deviceType?: string;
  type?: string;
  name?: string;
};

type CameraInfoResponse = {
  returnValue?: boolean;
  info?: Record<string, unknown>;
};

type CameraCoverResponse = {
  returnValue?: boolean;
  covered?: boolean;
  isCovered?: boolean;
};

type DatabaseResponse = {
  returnValue?: boolean;
  results?: unknown[];
  errorCode?: number;
  errorText?: string;
};

export type WebOSCameraProbe = {
  available: boolean;
  covered: boolean | null;
  deviceUri: string | null;
  source: 'webos-camera' | 'browser-fallback';
};

export async function probeWebOSCamera(): Promise<WebOSCameraProbe> {
  if (!isLunaServiceAvailable()) {
    return browserCameraProbe();
  }

  try {
    const list = await requestLuna<CameraListResponse>(cameraService, {
      method: 'getList',
      parameters: {}
    });
    const device = (list.deviceList ?? list.devices ?? []).find((candidate) => {
      const type = candidate.deviceType ?? candidate.type ?? '';
      return type === '' || type.includes('camera') || type.includes('video');
    });
    const deviceUri = device?.uri ?? device?.deviceUri ?? null;
    if (deviceUri) {
      await requestLuna<CameraInfoResponse>(cameraService, {
        method: 'getInfo',
        parameters: {uri: deviceUri}
      });
    }
    let covered: boolean | null = null;
    try {
      const cover = await requestLuna<CameraCoverResponse>(cameraService, {
        method: 'isCovered',
        parameters: {}
      });
      covered = cover.covered ?? cover.isCovered ?? null;
    } catch {
      covered = null;
    }
    return {
      available: Boolean(deviceUri),
      covered,
      deviceUri,
      source: 'webos-camera'
    };
  } catch {
    return browserCameraProbe();
  }
}

export async function cacheProfileInWebOSDatabase(profileId: string, payload: ProfileFormPayload): Promise<boolean> {
  if (!isLunaServiceAvailable()) {
    return false;
  }

  try {
    await ensureProfileKind();
    const response = await requestLuna<DatabaseResponse>(databaseService, {
      method: 'put',
      parameters: {
        objects: [
          {
            _kind: profileKind,
            profileId,
            name: payload.name,
            mode: payload.mode,
            preferenceTags: payload.preferenceTags,
            pin: payload.pin,
            faceDescriptor: payload.faceDescriptor ?? '',
            updatedAt: new Date().toISOString()
          }
        ]
      }
    });
    return response.returnValue !== false;
  } catch {
    return false;
  }
}

async function ensureProfileKind() {
  const appId = window.webOS?.fetchAppId?.() ?? 'com.yonsei.contextaware.homehub';
  await requestLuna<DatabaseResponse>(databaseService, {
    method: 'putKind',
    parameters: {
      id: profileKind,
      owner: appId,
      indexes: [
        {name: 'profileId', props: [{name: 'profileId'}]},
        {name: 'mode', props: [{name: 'mode'}]}
      ]
    }
  });
  await requestLuna<DatabaseResponse>(databaseService, {
    method: 'putPermissions',
    parameters: {
      permissions: [
        {
          type: 'db.kind',
          object: profileKind,
          caller: appId,
          operations: {read: 'allow', create: 'allow', update: 'allow', delete: 'allow'}
        }
      ]
    }
  });
}

function browserCameraProbe(): WebOSCameraProbe {
  return {
    available: Boolean(navigator.mediaDevices?.getUserMedia),
    covered: null,
    deviceUri: null,
    source: 'browser-fallback'
  };
}
