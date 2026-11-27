import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { useI18n } from '../../../i18n/I18nProvider';
import { AppNav } from '../../analytics/components/AppNav';
import { PeriodSelector } from '../../analytics/components/PeriodSelector';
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
import { getPeriodDayCount, shiftDayKey, todayKeyInKyiv } from '../../analytics/utils/format';
import type { PeriodKey } from '../../analytics/utils/types';
import type { PublicUser } from '../../auth/utils/types';
import { BodyPanel } from '../components/BodyPanel';

type Props = {
  user: PublicUser;
  onLogout: () => void;
};

function presetKeys(period: Exclude<PeriodKey, 'custom'>) {
  const days = getPeriodDayCount(period);
  const toKey = todayKeyInKyiv();
  const fromKey = shiftDayKey(toKey, -(days - 1));
  return { fromKey, toKey };
}

function isValidRange(from: string, to: string) {
  return Boolean(from && to && from <= to);
}

export function BodyPage({ user, onLogout }: Props) {
  const { t } = useI18n();
  const [period, setPeriod] = useState<PeriodKey>('30d');
  const [customFrom, setCustomFrom] = useState(() => presetKeys('30d').fromKey);
  const [customTo, setCustomTo] = useState(() => todayKeyInKyiv());
  const [appliedCustom, setAppliedCustom] = useState<{ from: string; to: string } | null>(null);

  const rangeKeys = useMemo(() => {
    if (period === 'custom' && appliedCustom) {
      return { fromKey: appliedCustom.from, toKey: appliedCustom.to };
    }
    return presetKeys(period === 'custom' ? '30d' : period);
  }, [period, appliedCustom]);

  function handlePresetChange(next: Exclude<PeriodKey, 'custom'>) {
    setPeriod(next);
    const keys = presetKeys(next);
    setCustomFrom(keys.fromKey);
    setCustomTo(keys.toKey);
    setAppliedCustom(null);
  }

  function handleCustomFromChange(value: string) {
    setCustomFrom(value);
    if (isValidRange(value, customTo)) {
      setAppliedCustom({ from: value, to: customTo });
      setPeriod('custom');
    }
  }

  function handleCustomToChange(value: string) {
    setCustomTo(value);
    if (isValidRange(customFrom, value)) {
      setAppliedCustom({ from: customFrom, to: value });
      setPeriod('custom');
    }
  }

  function handleApplyCustom() {
    if (!isValidRange(customFrom, customTo)) {
      return;
    }
    setAppliedCustom({ from: customFrom, to: customTo });
    setPeriod('custom');
  }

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
      <AppNav active="body" />
      <Lead>{t('bodyPageLead')}</Lead>

      <PeriodSelector
        value={period}
        customFrom={customFrom}
        customTo={customTo}
        onPresetChange={handlePresetChange}
        onCustomFromChange={handleCustomFromChange}
        onCustomToChange={handleCustomToChange}
        onApplyCustom={handleApplyCustom}
      />

      <Section>
        <SectionTitle>{t('bodyTitle')}</SectionTitle>
        <SectionLead>{t('bodyLead')}</SectionLead>
        <BodyPanel from={rangeKeys.fromKey} to={rangeKeys.toKey} onUnauthorized={onLogout} />
      </Section>
    </PageShell>
  );
}
