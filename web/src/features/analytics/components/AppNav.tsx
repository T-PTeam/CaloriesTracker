import { Link } from 'react-router-dom';
import { useI18n } from '../../../i18n/I18nProvider';
import { AppNavLink, AppNavRow } from '../styled-components/analytics.styles';

type Props = {
  active: 'analytics' | 'body' | 'profile';
};

export function AppNav({ active }: Props) {
  const { t } = useI18n();

  return (
    <AppNavRow>
      <AppNavLink as={Link} to="/app" $active={active === 'analytics'}>
        {t('navAnalytics')}
      </AppNavLink>
      <AppNavLink as={Link} to="/app/body" $active={active === 'body'}>
        {t('navBody')}
      </AppNavLink>
      <AppNavLink as={Link} to="/app/profile" $active={active === 'profile'}>
        {t('navProfile')}
      </AppNavLink>
    </AppNavRow>
  );
}
