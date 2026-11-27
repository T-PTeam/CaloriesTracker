import { Link } from 'react-router-dom';
import { LanguageSwitcher } from '../../../i18n/LanguageSwitcher';
import { useI18n } from '../../../i18n/I18nProvider';
import { AppNav } from '../../analytics/components/AppNav';
import {
  Brand,
  GhostButton,
  Lead,
  PageShell,
  Section,
  SectionLead,
  SectionTitle,
  TopBar,
  UserMeta,
} from '../../analytics/styled-components/analytics.styles';
import type { PublicUser } from '../../auth/utils/types';
import { ProfileForm } from '../components/ProfileForm';
import { SettingsBlock } from '../styled-components/profile.styles';

type Props = {
  user: PublicUser;
  onLogout: () => void;
};

export function ProfilePage({ user, onLogout }: Props) {
  const { t } = useI18n();

  return (
    <PageShell>
      <TopBar>
        <Brand as={Link} to="/">
          {t('brand')}
        </Brand>
        <UserMeta>
          <span>{user.email}</span>
          <GhostButton type="button" onClick={onLogout}>
            {t('logout')}
          </GhostButton>
        </UserMeta>
      </TopBar>
      <AppNav active="profile" />
      <Lead>{t('profilePageLead')}</Lead>

      <Section>
        <SectionTitle>{t('profileTitle')}</SectionTitle>
        <SectionLead>{t('profileLead')}</SectionLead>
        <ProfileForm onUnauthorized={onLogout} />
      </Section>

      <Section>
        <SectionTitle>{t('settingsTitle')}</SectionTitle>
        <SectionLead>{t('settingsLead')}</SectionLead>
        <SettingsBlock>
          <LanguageSwitcher showLabel />
        </SettingsBlock>
      </Section>
    </PageShell>
  );
}
