const DISMISS_KEY = 'calories_onboarding_dismissed';

export function isOnboardingDismissed(): boolean {
  return localStorage.getItem(DISMISS_KEY) === '1';
}

export function dismissOnboarding(): void {
  localStorage.setItem(DISMISS_KEY, '1');
}
