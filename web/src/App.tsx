import { useCallback, useEffect, useState } from 'react';
import { BrowserRouter, Navigate, Route, Routes, useNavigate } from 'react-router-dom';
import { AnalyticsPage } from './features/analytics/page/AnalyticsPage';
import { GlobalStyle } from './features/analytics/styled-components/analytics.styles';
import { fetchMe, logout, updateLanguage } from './features/auth/apiService/authApi';
import { LoginPage } from './features/auth/page/LoginPage';
import { RegisterPage } from './features/auth/page/RegisterPage';
import { getStoredUser, getToken } from './features/auth/utils/session';
import type { PublicUser } from './features/auth/utils/types';
import { BodyPage } from './features/body/page/BodyPage';
import { CookieBanner } from './features/landing/components/CookieBanner';
import { OnboardingChecklist } from './features/landing/components/OnboardingChecklist';
import { PageViews } from './features/landing/components/PageViews';
import { LandingPage } from './features/landing/page/LandingPage';
import { LegalPage } from './features/landing/page/LegalPage';
import { ProfilePage } from './features/profile/page/ProfilePage';
import { I18nProvider, useI18n } from './i18n/I18nProvider';
import { isLocale, type Locale } from './i18n/messages';

function App() {
  const [user, setUser] = useState<PublicUser | null>(getStoredUser());
  const [booting, setBooting] = useState(Boolean(getToken()));

  useEffect(() => {
    let cancelled = false;
    const token = getToken();
    if (!token) {
      setBooting(false);
      return;
    }

    void (async () => {
      try {
        const me = await fetchMe();
        if (!cancelled) {
          setUser(me);
        }
      } catch {
        if (!cancelled) {
          logout();
          setUser(null);
        }
      } finally {
        if (!cancelled) {
          setBooting(false);
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, []);

  const handleLogout = useCallback(() => {
    logout();
    setUser(null);
  }, []);

  const handleLocaleChange = useCallback(async (locale: Locale) => {
    if (!getToken()) {
      return;
    }
    try {
      const updated = await updateLanguage(locale);
      setUser(updated);
    } catch {
      return;
    }
  }, []);

  const initialLocale: Locale | null = isLocale(user?.language) ? user.language : null;

  return (
    <BrowserRouter>
      <I18nProvider initialLocale={initialLocale} onLocaleChange={handleLocaleChange}>
        <GlobalStyle />
        <CookieBanner />
        <PageViews />
        <Routes>
          <Route path="/" element={<LandingOrHealthRedirect />} />
          <Route path="/privacy" element={<LegalPage kind="privacy" />} />
          <Route path="/terms" element={<LegalPage kind="terms" />} />
          <Route
            path="/login"
            element={
              user ? (
                <Navigate to="/app" replace />
              ) : (
                <LoginRoute onSuccess={() => setUser(getStoredUser())} />
              )
            }
          />
          <Route
            path="/register"
            element={
              user ? (
                <Navigate to="/app" replace />
              ) : (
                <RegisterRoute onSuccess={() => setUser(getStoredUser())} />
              )
            }
          />
          <Route
            path="/app"
            element={<AppRoute booting={booting} user={user} onLogout={handleLogout} />}
          />
          <Route
            path="/app/body"
            element={<BodyRoute booting={booting} user={user} onLogout={handleLogout} />}
          />
          <Route
            path="/app/profile"
            element={<ProfileRoute booting={booting} user={user} onLogout={handleLogout} />}
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </I18nProvider>
    </BrowserRouter>
  );
}

function LandingOrHealthRedirect() {
  const params = new URLSearchParams(window.location.search);
  const health = params.get('health');
  if (health && getToken()) {
    return <Navigate to={`/app/body?health=${encodeURIComponent(health)}`} replace />;
  }
  return <LandingPage />;
}

function LoginRoute({ onSuccess }: { onSuccess: () => void }) {
  const navigate = useNavigate();
  return (
    <LoginPage
      onSuccess={() => {
        onSuccess();
        navigate('/app');
      }}
      onGoRegister={() => navigate('/register')}
    />
  );
}

function RegisterRoute({ onSuccess }: { onSuccess: () => void }) {
  const navigate = useNavigate();
  return (
    <RegisterPage
      onSuccess={() => {
        onSuccess();
        navigate('/app');
      }}
      onGoLogin={() => navigate('/login')}
    />
  );
}

function AppRoute({
  booting,
  user,
  onLogout,
}: {
  booting: boolean;
  user: PublicUser | null;
  onLogout: () => void;
}) {
  const { t } = useI18n();
  if (booting) {
    return <p>{t('loading')}</p>;
  }
  if (!user) {
    return <Navigate to="/login" replace />;
  }
  return (
    <>
      <OnboardingChecklist />
      <AnalyticsPage user={user} onLogout={onLogout} />
    </>
  );
}

function BodyRoute({
  booting,
  user,
  onLogout,
}: {
  booting: boolean;
  user: PublicUser | null;
  onLogout: () => void;
}) {
  const { t } = useI18n();
  if (booting) {
    return <p>{t('loading')}</p>;
  }
  if (!user) {
    return <Navigate to="/login" replace />;
  }
  return <BodyPage user={user} onLogout={onLogout} />;
}

function ProfileRoute({
  booting,
  user,
  onLogout,
}: {
  booting: boolean;
  user: PublicUser | null;
  onLogout: () => void;
}) {
  const { t } = useI18n();
  if (booting) {
    return <p>{t('loading')}</p>;
  }
  if (!user) {
    return <Navigate to="/login" replace />;
  }
  return <ProfilePage user={user} onLogout={onLogout} />;
}

export default App;
