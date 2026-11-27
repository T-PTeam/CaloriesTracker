import { Link } from 'react-router-dom';
import { useI18n } from '../../../i18n/I18nProvider';
import { SiteFooter } from '../components/SiteFooter';
import { SiteHeader } from '../components/SiteHeader';
import {
  CtaRow,
  Disclaimer,
  Hero,
  HeroLead,
  HeroTitle,
  LandingShell,
  PrimaryCta,
  SecondaryCta,
  Step,
  Steps,
} from '../styled-components/landing.styles';
import { telegramBotUrl } from '../utils/publicLinks';
import { getToken } from '../../auth/utils/session';

export function LandingPage() {
  const { t } = useI18n();
  const signedIn = Boolean(getToken());

  return (
    <LandingShell>
      <SiteHeader signedIn={signedIn} />
      <Hero>
        <HeroTitle>{t('heroTitle')}</HeroTitle>
        <HeroLead>{t('heroLead')}</HeroLead>
        <CtaRow>
          <PrimaryCta as={Link} to="/register">
            {t('heroCtaRegister')}
          </PrimaryCta>
          <SecondaryCta as={Link} to="/login">
            {t('heroCtaLogin')}
          </SecondaryCta>
          {telegramBotUrl ? (
            <SecondaryCta href={telegramBotUrl}>{t('heroCtaTelegram')}</SecondaryCta>
          ) : null}
        </CtaRow>
      </Hero>
      <h2>{t('howTitle')}</h2>
      <Steps>
        <Step>{t('howStep1')}</Step>
        <Step>{t('howStep2')}</Step>
        <Step>{t('howStep3')}</Step>
      </Steps>
      <Disclaimer>{t('estimateDisclaimer')}</Disclaimer>
      <SiteFooter />
    </LandingShell>
  );
}
