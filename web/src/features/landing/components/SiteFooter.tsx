import { Link } from 'react-router-dom';
import { useI18n } from '../../../i18n/I18nProvider';
import { FooterLink, SiteFooterBar } from '../styled-components/landing.styles';
import { supportEmail } from '../utils/publicLinks';

export function SiteFooter() {
  const { t } = useI18n();
  return (
    <SiteFooterBar>
      <FooterLink as={Link} to="/privacy">
        {t('footerPrivacy')}
      </FooterLink>
      <FooterLink as={Link} to="/terms">
        {t('footerTerms')}
      </FooterLink>
      <FooterLink href={`mailto:${supportEmail}`}>{t('footerSupport')}</FooterLink>
    </SiteFooterBar>
  );
}
