declare global {
  interface Window {
    __HOME_HUB_API_BASE_URL__?: string;
  }
}

const defaultApiPort = '8080';
const buildTimeApiBaseUrl = import.meta.env.VITE_HOME_HUB_API_BASE_URL as string | undefined;

export function getApiBaseUrl(): string {
  const runtimeBaseUrl = window.__HOME_HUB_API_BASE_URL__?.trim();
  if (runtimeBaseUrl) {
    return trimTrailingSlash(runtimeBaseUrl);
  }

  const storedBaseUrl = window.localStorage.getItem('homeHubApiBaseUrl')?.trim();
  if (storedBaseUrl) {
    return trimTrailingSlash(storedBaseUrl);
  }

  const buildTimeBaseUrl = buildTimeApiBaseUrl?.trim();
  if (buildTimeBaseUrl) {
    return trimTrailingSlash(buildTimeBaseUrl);
  }

  const hostname = window.location.hostname || 'localhost';
  return `http://${hostname}:${defaultApiPort}/api/v1`;
}

function trimTrailingSlash(value: string): string {
  return value.replace(/\/$/, '');
}
