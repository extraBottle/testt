import LS2Request from '@enact/webos/LS2Request';

type LunaRequestOptions = {
  method: string;
  parameters?: Record<string, unknown>;
  subscribe?: boolean;
  timeout?: number;
};

type WebOSRequestOptions = LunaRequestOptions & {
  onSuccess: (response: unknown) => void;
  onFailure: (error: unknown) => void;
  onComplete?: (response: unknown) => void;
};

type WebOSRequestHandle = {
  cancel?: () => void;
};

export function isLunaServiceAvailable(): boolean {
  return (
    typeof window === 'object' &&
    Boolean(window.webOS?.service?.request ?? window.WebOSServiceBridge ?? window.PalmServiceBridge)
  );
}

export function requestLuna<T>(serviceUri: string, options: LunaRequestOptions): Promise<T> {
  return new Promise((resolve, reject) => {
    const requestOptions: WebOSRequestOptions = {
      ...options,
      parameters: options.parameters ?? {},
      onSuccess: (response) => resolve(response as T),
      onFailure: reject
    };

    if (window.webOS?.service?.request) {
      window.webOS.service.request(serviceUri, requestOptions);
      return;
    }

    const request = new LS2Request();
    request.send({
      service: serviceUri.replace(/^luna:\/\//, ''),
      method: options.method,
      parameters: options.parameters ?? {},
      timeout: options.timeout ?? 5000,
      onSuccess: requestOptions.onSuccess,
      onFailure: requestOptions.onFailure
    });
  });
}

declare global {
  interface Window {
    PalmServiceBridge?: unknown;
    WebOSServiceBridge?: unknown;
    webOS?: {
      service?: {
        request: (serviceUri: string, options: WebOSRequestOptions) => WebOSRequestHandle;
      };
      fetchAppId?: () => string;
      fetchAppRootPath?: () => string;
    };
  }
}
