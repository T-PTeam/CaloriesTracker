import { useI18n } from '../../../i18n/I18nProvider';
import { getToken } from '../../auth/utils/session';
import { SiteFooter } from '../components/SiteFooter';
import { SiteHeader } from '../components/SiteHeader';
import {
  LandingShell,
  LegalArticle,
  LegalBody,
  LegalShell,
  LegalTitle,
} from '../styled-components/landing.styles';

type Props = {
  kind: 'privacy' | 'terms';
};

export function LegalPage({ kind }: Props) {
  const { t } = useI18n();
  const title = kind === 'privacy' ? t('privacyTitle') : t('termsTitle');
  const body = kind === 'privacy' ? t('privacyBody') : t('termsBody');

  return (
    <LandingShell>
      <SiteHeader signedIn={Boolean(getToken())} />
      <LegalShell>
        <LegalArticle>
          <LegalTitle>{title}</LegalTitle>
          <LegalBody>{body}</LegalBody>
        </LegalArticle>
        <SiteFooter />
      </LegalShell>
    </LandingShell>
  );
}
