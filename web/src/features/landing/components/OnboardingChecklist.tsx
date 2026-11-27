import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useI18n } from '../../../i18n/I18nProvider';
import {
  CookieButton,
  OnboardCard,
  OnboardList,
  OnboardTitle,
} from '../styled-components/landing.styles';
import { dismissOnboarding, isOnboardingDismissed } from '../utils/onboarding';
import { telegramBotUrl } from '../utils/publicLinks';

export function OnboardingChecklist() {
  const { t } = useI18n();
  const [open, setOpen] = useState(() => !isOnboardingDismissed());

  if (!open) {
    return null;
  }

  return (
    <OnboardCard>
      <OnboardTitle>{t('onboardTitle')}</OnboardTitle>
      <OnboardList>
        <li>{telegramBotUrl ? <a href={telegramBotUrl}>{t('onboardBot')}</a> : t('onboardBot')}</li>
        <li>
          <Link to="/app/profile">{t('onboardProfile')}</Link>
        </li>
      </OnboardList>
      <CookieButton
        type="button"
        onClick={() => {
          dismissOnboarding();
          setOpen(false);
        }}
      >
        {t('onboardDismiss')}
      </CookieButton>
    </OnboardCard>
  );
}
