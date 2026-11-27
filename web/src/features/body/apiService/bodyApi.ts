import { getToken } from '../../auth/utils/session';
import { apiUrl } from '../../../utils/apiUrl';
import type { BodyMeasurement, BodyMeasurementInput, BodyStatus } from '../utils/types';

async function parseError(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as { error?: string };
    return body.error || `Request failed with ${response.status}`;
  } catch {
    return `Request failed with ${response.status}`;
  }
}

async function authFetch(path: string, init: RequestInit = {}): Promise<Response> {
  const token = getToken();
  const headers = new Headers(init.headers);
  headers.set('Accept', 'application/json');
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  return fetch(apiUrl(path), { ...init, headers });
}

export async function fetchBodyStatus(): Promise<BodyStatus> {
  const response = await authFetch('/api/body/status');
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
  return (await response.json()) as BodyStatus;
}

export async function fetchBodyMeasurements(from: string, to: string): Promise<BodyMeasurement[]> {
  const params = new URLSearchParams({ from, to });
  const response = await authFetch(`/api/body/measurements?${params}`);
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
  const body = (await response.json()) as { measurements: BodyMeasurement[] };
  return body.measurements ?? [];
}

export async function createBodyMeasurement(
  payload: BodyMeasurementInput,
): Promise<BodyMeasurement> {
  const response = await authFetch('/api/body/measurements', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
  return (await response.json()) as BodyMeasurement;
}

export async function deleteBodyMeasurement(id: number): Promise<void> {
  const response = await authFetch(`/api/body/measurements/${id}`, { method: 'DELETE' });
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
}

export async function getGoogleConnectUrl(): Promise<string> {
  const response = await authFetch('/api/health/google/connect');
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
  const body = (await response.json()) as { url: string };
  return body.url;
}

export async function syncGoogleFit(): Promise<number> {
  const response = await authFetch('/api/health/google/sync', { method: 'POST' });
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
  const body = (await response.json()) as { imported: number };
  return body.imported ?? 0;
}

export async function disconnectGoogleFit(): Promise<void> {
  const response = await authFetch('/api/health/google', { method: 'DELETE' });
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
}

export async function enableAppleHealth(): Promise<BodyStatus> {
  const response = await authFetch('/api/health/apple/enable', { method: 'POST' });
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
  return (await response.json()) as BodyStatus;
}

export async function disconnectAppleHealth(): Promise<void> {
  const response = await authFetch('/api/health/apple', { method: 'DELETE' });
  if (!response.ok) {
    throw new Error(await parseError(response));
  }
}
