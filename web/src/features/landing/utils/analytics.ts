import { gaMeasurementId } from './publicLinks';
import { readConsent } from './consent';

let loaded = false;

export function loadAnalytics(): void {
  if (loaded || !gaMeasurementId || readConsent() !== 'accepted') {
    return;
  }
  loaded = true;
  const script = document.createElement('script');
  script.async = true;
  script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(gaMeasurementId)}`;
  document.head.appendChild(script);
  const w = window as Window & { dataLayer?: unknown[]; gtag?: (...args: unknown[]) => void };
  w.dataLayer = w.dataLayer || [];
  w.gtag = function gtag(...args: unknown[]) {
    w.dataLayer?.push(args);
  };
  w.gtag('js', new Date());
  w.gtag('config', gaMeasurementId, { send_page_view: false });
}

export function trackPageView(path: string): void {
  if (readConsent() !== 'accepted' || !gaMeasurementId) {
    return;
  }
  loadAnalytics();
  const w = window as Window & { gtag?: (...args: unknown[]) => void };
  w.gtag?.('event', 'page_view', {
    page_path: path,
    page_title: document.title,
  });
}
