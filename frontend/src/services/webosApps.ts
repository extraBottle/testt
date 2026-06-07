import type {HomeApp} from '../types/home';
import {isLunaServiceAvailable, requestLuna} from './webosLuna';

const favoriteStorageKey = 'homeHubFavoriteAppIds';
const orderStorageKey = 'homeHubAppOrder';
const knownWebOSLaunchIds: Record<string, string> = {
  'app-live-tv': 'com.webos.app.livetv',
  'app-youtube': 'youtube.leanback.v4',
  'app-settings': 'com.palm.app.settings',
  'app-weather': 'com.webos.app.weather'
};

type WebOSApplication = {
  id?: string;
  appId?: string;
  title?: string;
  defaultWindowType?: string;
  icon?: string;
  largeIcon?: string;
  type?: string;
  visible?: boolean;
};

type WebOSListAppsResponse = {
  returnValue?: boolean;
  apps?: WebOSApplication[];
};

type WebOSLaunchResponse = {
  returnValue?: boolean;
};

export function isWebOSServiceAvailable(): boolean {
  return isLunaServiceAvailable();
}

export async function fetchInstalledWebOSApps(fallbackApps: HomeApp[]): Promise<HomeApp[]> {
  if (!isWebOSServiceAvailable()) {
    return applyLocalLauncherState(fallbackApps, 'mock');
  }

  const response = await requestLuna<WebOSListAppsResponse>('luna://com.webos.applicationManager', {
    method: 'listApps',
    parameters: {}
  });

  const installedApps = (response.apps ?? [])
    .map(mapWebOSApp)
    .filter((app): app is HomeApp => Boolean(app))
    .filter((app) => app.id !== 'com.yonsei.contextaware.homehub');

  return applyLocalLauncherState(installedApps.length > 0 ? installedApps : fallbackApps, installedApps.length > 0 ? 'webos' : 'mock');
}

export async function launchWebOSApp(app: HomeApp): Promise<boolean> {
  if (!isWebOSServiceAvailable()) {
    return false;
  }

  const launchId = app.launchId ?? app.id;
  const response = await requestLuna<WebOSLaunchResponse>('luna://com.webos.applicationManager', {
    method: 'launch',
    parameters: {id: launchId}
  });
  return response.returnValue !== false;
}

export function setFavoriteApp(apps: HomeApp[], appId: string, pinned: boolean): HomeApp[] {
  const favorites = new Set(getStoredIds(favoriteStorageKey));
  if (pinned) {
    favorites.add(appId);
  } else {
    favorites.delete(appId);
  }
  localStorage.setItem(favoriteStorageKey, JSON.stringify([...favorites]));
  return applyLocalLauncherState(
    apps.map((app) => (app.id === appId ? {...app, pinned} : app)),
    apps[0]?.source ?? 'webos'
  );
}

export function moveLauncherApp(apps: HomeApp[], appId: string, direction: -1 | 1): HomeApp[] {
  const index = apps.findIndex((app) => app.id === appId);
  const targetIndex = index + direction;
  if (index < 0 || targetIndex < 0 || targetIndex >= apps.length) {
    return apps;
  }

  const nextApps = [...apps];
  [nextApps[index], nextApps[targetIndex]] = [nextApps[targetIndex], nextApps[index]];
  localStorage.setItem(orderStorageKey, JSON.stringify(nextApps.map((app) => app.id)));
  return nextApps.map((app, position) => ({...app, position}));
}

function mapWebOSApp(app: WebOSApplication, index: number): HomeApp | null {
  const id = app.id ?? app.appId;
  if (!id || app.visible === false) {
    return null;
  }

  return {
    id,
    launchId: id,
    name: app.title ?? id,
    category: app.type ?? app.defaultWindowType ?? 'installed',
    icon: '',
    iconUrl: app.largeIcon ?? app.icon,
    position: index,
    pinned: false,
    source: 'webos'
  };
}

function applyLocalLauncherState(apps: HomeApp[], source: HomeApp['source']): HomeApp[] {
  const favoriteIds = new Set(getStoredIds(favoriteStorageKey));
  const orderedIds = getStoredIds(orderStorageKey);
  const orderIndex = new Map(orderedIds.map((id, index) => [id, index]));

  return apps
    .map((app, index) => ({
      ...app,
      icon: app.icon ?? '',
      launchId: app.launchId ?? knownWebOSLaunchIds[app.id] ?? app.id,
      pinned: favoriteIds.size > 0 ? favoriteIds.has(app.id) : app.pinned,
      position: orderIndex.get(app.id) ?? app.position ?? index,
      source
    }))
    .sort((a, b) => {
      if (a.pinned !== b.pinned) {
        return a.pinned ? -1 : 1;
      }
      return a.position - b.position;
    })
    .map((app, position) => ({...app, position}));
}

function getStoredIds(key: string): string[] {
  try {
    const value = localStorage.getItem(key);
    const parsed = value ? JSON.parse(value) : [];
    return Array.isArray(parsed) ? parsed.filter((item): item is string => typeof item === 'string') : [];
  } catch {
    return [];
  }
}
