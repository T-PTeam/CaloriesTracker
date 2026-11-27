import { useState } from 'react';
import { useI18n } from '../../../i18n/I18nProvider';
import {
  CookieActions,
  CookieBar,
  CookieButton,
  CookieGhost,
} from '../styled-components/landing.styles';
import { loadAnalytics } from '../utils/analytics';
import { readConsent, saveConsent } from '../utils/consent';

export function CookieBanner() {
  const { t } = useI18n();
  const [choice, setChoice] = useState(readConsent);

  if (choice) {
    return null;
  }

  return (
    <CookieBar>
      <p>{t('cookieLead')}</p>
      <CookieActions>
        <CookieGhost
          type="button"
          onClick={() => {
            saveConsent('rejected');
            setChoice('rejected');
          }}
        >
          {t('cookieReject')}
        </CookieGhost>
        <CookieButton
          type="button"
          onClick={() => {
            saveConsent('accepted');
            setChoice('accepted');
            loadAnalytics();
          }}
        >
          {t('cookieAccept')}
        </CookieButton>
      </CookieActions>
    </CookieBar>
  );
}
