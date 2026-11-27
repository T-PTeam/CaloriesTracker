const CONSENT_KEY = 'calories_analytics_consent';

export type AnalyticsConsent = 'accepted' | 'rejected';

export function readConsent(): AnalyticsConsent | null {
  const value = localStorage.getItem(CONSENT_KEY);
  if (value === 'accepted' || value === 'rejected') {
    return value;
  }
  return null;
}

export function saveConsent(value: AnalyticsConsent): void {
  localStorage.setItem(CONSENT_KEY, value);
}
