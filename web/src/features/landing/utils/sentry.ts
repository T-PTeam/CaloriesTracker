import * as Sentry from '@sentry/react';
import { sentryDsn } from './publicLinks';

export function initSentry(): void {
  if (!sentryDsn) {
    return;
  }
  Sentry.init({
    dsn: sentryDsn,
    dataCollection: {
      userInfo: false,
    },
  });
}
