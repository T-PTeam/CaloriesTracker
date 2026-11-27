import { Link } from 'react-router-dom';
import { useI18n } from '../../../i18n/I18nProvider';
import { getToken } from '../../auth/utils/session';
import { HeroShowcase } from '../components/HeroShowcase';
import { SiteFooter } from '../components/SiteFooter';
import { SiteHeader } from '../components/SiteHeader';
import {
  BelowFold,
  ContentSection,
  CtaRow,
  Disclaimer,
  FeatureItem,
  FeatureList,
  FeatureText,
  FeatureTitle,
  HeroBrand,
  HeroCopy,
  HeroInner,
  HeroLead,
  HeroStage,
  HeroTitle,
  LandingShell,
  PrimaryCta,
  SecondaryCta,
  SectionHeading,
  SectionLead,
  SisterAction,
  SisterLink,
  SisterList,
  SisterMeta,
  SisterName,
  Step,
  StepIndex,
  Steps,
} from '../styled-components/landing.styles';
import { cashNovaUrl, fitTrackerUrl, telegramBotUrl } from '../utils/publicLinks';

export function LandingPage() {
  const { t } = useI18n();
  const signedIn = Boolean(getToken());

  return (
    <LandingShell>
      <SiteHeader signedIn={signedIn} />
      <HeroStage>
        <HeroInner>
          <HeroCopy>
            <HeroBrand>{t('brand')}</HeroBrand>
            <HeroTitle>{t('heroTitle')}</HeroTitle>
            <HeroLead>{t('heroLead')}</HeroLead>
            <CtaRow>
              {signedIn ? (
                <PrimaryCta as={Link} to="/app">
                  {t('navApp')}
                </PrimaryCta>
              ) : (
                <>
                  <PrimaryCta as={Link} to="/register">
                    {t('heroCtaRegister')}
                  </PrimaryCta>
                  <SecondaryCta as={Link} to="/login">
                    {t('heroCtaLogin')}
                  </SecondaryCta>
                </>
              )}
              {telegramBotUrl ? (
                <SecondaryCta href={telegramBotUrl} target="_blank" rel="noreferrer">
                  {t('heroCtaTelegram')}
                </SecondaryCta>
              ) : null}
            </CtaRow>
          </HeroCopy>
          <HeroShowcase />
        </HeroInner>
      </HeroStage>
      <BelowFold>
        <ContentSection>
          <SectionHeading>{t('howTitle')}</SectionHeading>
          <Steps>
            <Step>
              <StepIndex>01</StepIndex>
              {t('howStep1')}
            </Step>
            <Step>
              <StepIndex>02</StepIndex>
              {t('howStep2')}
            </Step>
            <Step>
              <StepIndex>03</StepIndex>
              {t('howStep3')}
            </Step>
          </Steps>
        </ContentSection>

        <ContentSection>
          <SectionHeading>{t('productTitle')}</SectionHeading>
          <SectionLead>{t('productLead')}</SectionLead>
          <FeatureList>
            <FeatureItem>
              <FeatureTitle>{t('productFeature1Title')}</FeatureTitle>
              <FeatureText>{t('productFeature1Text')}</FeatureText>
            </FeatureItem>
            <FeatureItem>
              <FeatureTitle>{t('productFeature2Title')}</FeatureTitle>
              <FeatureText>{t('productFeature2Text')}</FeatureText>
            </FeatureItem>
            <FeatureItem>
              <FeatureTitle>{t('productFeature3Title')}</FeatureTitle>
              <FeatureText>{t('productFeature3Text')}</FeatureText>
            </FeatureItem>
          </FeatureList>
        </ContentSection>

        <ContentSection>
          <SectionHeading>{t('familyTitle')}</SectionHeading>
          <SectionLead>{t('familyLead')}</SectionLead>
          <SisterList>
            <SisterLink href={fitTrackerUrl} target="_blank" rel="noreferrer">
              <SisterName>FitTracker</SisterName>
              <SisterAction>{t('familyOpen')}</SisterAction>
              <SisterMeta>{t('familyFitTracker')}</SisterMeta>
            </SisterLink>
            <SisterLink href={cashNovaUrl} target="_blank" rel="noreferrer">
              <SisterName>CashNova</SisterName>
              <SisterAction>{t('familyOpen')}</SisterAction>
              <SisterMeta>{t('familyCashNova')}</SisterMeta>
            </SisterLink>
          </SisterList>
        </ContentSection>

        <Disclaimer>{t('estimateDisclaimer')}</Disclaimer>
        <SiteFooter />
      </BelowFold>
    </LandingShell>
  );
}
