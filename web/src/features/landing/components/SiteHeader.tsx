import { Link } from 'react-router-dom';
import { LanguageSwitcher } from '../../../i18n/LanguageSwitcher';
import { useI18n } from '../../../i18n/I18nProvider';
import { BrandLink, Nav, NavButton, NavLink, TopBar } from '../styled-components/landing.styles';

type Props = {
  signedIn: boolean;
};

export function SiteHeader({ signedIn }: Props) {
  const { t } = useI18n();
  return (
    <TopBar>
      <BrandLink as={Link} to="/">
        {t('brand')}
      </BrandLink>
      <Nav>
        <LanguageSwitcher />
        {signedIn ? (
          <NavButton as={Link} to="/app">
            {t('navApp')}
          </NavButton>
        ) : (
          <>
            <NavLink as={Link} to="/login">
              {t('navLogin')}
            </NavLink>
            <NavButton as={Link} to="/register">
              {t('navRegister')}
            </NavButton>
          </>
        )}
      </Nav>
    </TopBar>
  );
}
