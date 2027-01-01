import { ProjectOSClient } from '@projectos/api-client';

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1';

// Dev-mode persona switcher reads from sessionStorage so reviewers can preview role capabilities
// against the isolated dev workspace without modifying the database.
export const DEV_USER_STORAGE_KEY = 'projectos-dev-user-id';

export function getStoredDevUserId(): string | undefined {
  try {
    return sessionStorage.getItem(DEV_USER_STORAGE_KEY) || undefined;
  } catch {
    return undefined;
  }
}

export function setStoredDevUserId(userId: string | undefined) {
  try {
    if (userId) {
      sessionStorage.setItem(DEV_USER_STORAGE_KEY, userId);
    } else {
      sessionStorage.removeItem(DEV_USER_STORAGE_KEY);
    }
  } catch {
    // Ignore storage unavailability
  }
}

export const apiClient = new ProjectOSClient({
  baseUrl: API_BASE,
  timeoutMs: 15000,
  getDevUserId: getStoredDevUserId,
});

export function getWebSocketUrl(): string {
  const configured = import.meta.env.VITE_WS_URL;
  if (configured) return configured;
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${proto}//${window.location.host}/api/v1/realtime`;
}

export const appConfig = {
  appName: import.meta.env.VITE_APP_NAME || 'ProjectOS',
  appEnv: (import.meta.env.VITE_APP_ENV || 'development') as 'development' | 'testing' | 'staging' | 'production',
  apiBaseUrl: API_BASE,
  featureFlags: new Set(
    (import.meta.env.VITE_FEATURE_FLAGS || 'kanban,projects,work_items,dashboards,search,notifications,realtime,showcase')
      .split(',')
      .map((s: string) => s.trim())
      .filter(Boolean),
  ),
};
