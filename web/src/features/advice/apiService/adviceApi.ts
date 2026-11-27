import { clearSession, getToken } from '../../auth/utils/session';
import { apiUrl } from '../../../utils/apiUrl';
import type { AdviceResponse, MicroStatsSummary } from '../utils/types';

async function parseError(response: Response): Promise<string> {
  try {
    const body = (await response.json()) as { error?: string };
    return body.error || `Request failed with ${response.status}`;
  } catch {
    return `Request failed with ${response.status}`;
  }
}

async function authFetch(path: string, init?: RequestInit): Promise<Response> {
  const token = getToken();
  if (!token) {
    throw new Error('unauthorized');
  }

  const headers = new Headers(init?.headers);
  headers.set('Accept', 'application/json');
  headers.set('Authorization', `Bearer ${token}`);
  if (init?.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const response = await fetch(apiUrl(path), {
    ...init,
    headers,
  });

  if (!response.ok) {
    if (response.status === 401) {
      clearSession();
    }
    throw new Error(await parseError(response));
  }

  return response;
}

export async function fetchMicroStats(from: string, to: string): Promise<MicroStatsSummary> {
  const params = new URLSearchParams({ from, to });
  const response = await authFetch(`/api/stats/micros?${params.toString()}`);
  return response.json() as Promise<MicroStatsSummary>;
}

export async function fetchLatestAdvice(): Promise<AdviceResponse> {
  const response = await authFetch('/api/advice/latest');
  return response.json() as Promise<AdviceResponse>;
}

export async function generateAdvice(): Promise<AdviceResponse> {
  const response = await authFetch('/api/advice/generate', { method: 'POST' });
  return response.json() as Promise<AdviceResponse>;
}
