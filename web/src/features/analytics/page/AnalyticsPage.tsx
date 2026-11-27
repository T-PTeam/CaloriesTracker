import { useCallback, useEffect, useMemo, useState, useTransition } from 'react';
import {
  createMeal,
  deleteMeal,
  fetchMeals,
  fetchStatsSummary,
  reorderMeals,
  updateMeal,
} from '../apiService/analyticsApi';
import { Link } from 'react-router-dom';
import { CaloriesChart } from '../components/CaloriesChart';
import { AppNav } from '../components/AppNav';
import { MealHistory } from '../components/MealHistory';
import { PeriodSelector } from '../components/PeriodSelector';
import { TotalsRow } from '../components/TotalsRow';
import {
  Brand,
  DashboardSplit,
  GhostButton,
  Lead,
  PageShell,
  Section,
  SectionLead,
  SectionTitle,
  StatusText,
  TopBar,
  UserMeta,
} from '../styled-components/analytics.styles';
import { AdvicePanel } from '../../advice/components/AdvicePanel';
import { MicrosPanel } from '../../advice/components/MicrosPanel';
import { fetchLatestAdvice, fetchMicroStats } from '../../advice/apiService/adviceApi';
import type { DailyAdvice, MicroStatsSummary } from '../../advice/utils/types';
import {
  dayKeyToRangeISO,
  fillDailySeries,
  getPeriodDayCount,
  shiftDayKey,
  todayKeyInKyiv,
} from '../utils/format';
import type { Meal, MealItemInput, PeriodKey, StatsSummary } from '../utils/types';
import type { PublicUser } from '../../auth/utils/types';
import { ProfileForm } from '../../profile/components/ProfileForm';
import type { DailyTargets } from '../../profile/utils/types';
import { LanguageSwitcher } from '../../../i18n/LanguageSwitcher';
import { useI18n } from '../../../i18n/I18nProvider';

type AnalyticsPageProps = {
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

export function AnalyticsPage({ user, onLogout }: AnalyticsPageProps) {
  const { t } = useI18n();
  const [period, setPeriod] = useState<PeriodKey>('30d');
  const [customFrom, setCustomFrom] = useState(() => presetKeys('30d').fromKey);
  const [customTo, setCustomTo] = useState(() => todayKeyInKyiv());
  const [appliedCustom, setAppliedCustom] = useState<{ from: string; to: string } | null>(null);
  const [summary, setSummary] = useState<StatsSummary | null>(null);
  const [meals, setMeals] = useState<Meal[]>([]);
  const [micros, setMicros] = useState<MicroStatsSummary | null>(null);
  const [advice, setAdvice] = useState<DailyAdvice | null>(null);
  const [targets, setTargets] = useState<DailyTargets | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();
  const [reloadKey, setReloadKey] = useState(0);

  const refresh = useCallback(() => setReloadKey((value) => value + 1), []);

  const rangeKeys = useMemo(() => {
    if (period === 'custom' && appliedCustom) {
      return { fromKey: appliedCustom.from, toKey: appliedCustom.to };
    }
    return presetKeys(period === 'custom' ? '30d' : period);
  }, [period, appliedCustom]);

  useEffect(() => {
    let cancelled = false;
    const { from, to } = dayKeyToRangeISO(rangeKeys.fromKey, rangeKeys.toKey);

    setError(null);

    void (async () => {
      try {
        const [stats, mealsResponse, microStats, adviceResponse] = await Promise.all([
          fetchStatsSummary(from, to),
          fetchMeals(from, to),
          fetchMicroStats(from, to),
          fetchLatestAdvice(),
        ]);
        if (cancelled) {
          return;
        }
        startTransition(() => {
          setSummary(stats);
          setMeals(mealsResponse.meals);
          setMicros(microStats);
          setAdvice(adviceResponse.advice);
        });
      } catch (err) {
        if (cancelled) {
          return;
        }
        const message = err instanceof Error ? err.message : t('analyticsLoadFailed');
        setError(message);
        if (message.includes('unauthorized')) {
          onLogout();
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [rangeKeys, onLogout, reloadKey, t]);

  function handlePresetChange(next: Exclude<PeriodKey, 'custom'>) {
    setPeriod(next);
    const keys = presetKeys(next);
    setCustomFrom(keys.fromKey);
    setCustomTo(keys.toKey);
    setAppliedCustom(null);
  }

  function applyCustomRange(from: string, to: string) {
    if (!isValidRange(from, to)) {
      return;
    }
    setCustomFrom(from);
    setCustomTo(to);
    setAppliedCustom({ from, to });
    setPeriod('custom');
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
    applyCustomRange(customFrom, customTo);
  }

  async function handleCreate(payload: {
    raw_text?: string;
    created_at?: string;
    items?: MealItemInput[];
  }) {
    await createMeal(payload);
    refresh();
  }

  async function handleUpdate(
    id: number,
    payload: { raw_text?: string; created_at?: string; items?: MealItemInput[] },
  ) {
    await updateMeal(id, payload);
    refresh();
  }

  async function handleDelete(id: number) {
    await deleteMeal(id);
    refresh();
  }

  async function handleReorder(dateKey: string, mealIds: number[]) {
    await reorderMeals(dateKey, mealIds);
    refresh();
  }

  const chartDaily = useMemo(() => {
    if (!summary) {
      return [];
    }
    return fillDailySeries(rangeKeys.fromKey, rangeKeys.toKey, summary.daily);
  }, [summary, rangeKeys]);

  return (
    <PageShell>
      <TopBar>
        <Brand as={Link} to="/">
          {t('brand')}
        </Brand>
        <UserMeta>
          <LanguageSwitcher showLabel />
          <span>{user.email}</span>
          <GhostButton type="button" onClick={onLogout}>
            {t('logout')}
          </GhostButton>
        </UserMeta>
      </TopBar>
      <AppNav active="analytics" />
      <Lead>{t('analyticsLead')}</Lead>

      <Section>
        <SectionTitle>{t('profileTitle')}</SectionTitle>
        <SectionLead>{t('profileLead')}</SectionLead>
        <ProfileForm onUnauthorized={onLogout} onTargetsChange={setTargets} />
      </Section>

      <PeriodSelector
        value={period}
        customFrom={customFrom}
        customTo={customTo}
        onPresetChange={handlePresetChange}
        onCustomFromChange={handleCustomFromChange}
        onCustomToChange={handleCustomToChange}
        onApplyCustom={handleApplyCustom}
      />

      {error ? <StatusText $error>{error}</StatusText> : null}
      {isPending && !summary ? <StatusText>{t('loading')}</StatusText> : null}

      {summary ? (
        <>
          <TotalsRow summary={summary} targets={targets} />
          <DashboardSplit>
            <Section>
              <SectionTitle>{t('trendTitle')}</SectionTitle>
              <SectionLead>{t('trendLead')}</SectionLead>
              <CaloriesChart daily={chartDaily} targets={targets} />
            </Section>
            <Section>
              <SectionTitle>{t('adviceTitle')}</SectionTitle>
              <AdvicePanel advice={advice} onAdviceChange={setAdvice} onUnauthorized={onLogout} />
            </Section>
          </DashboardSplit>
          <Section>
            <SectionTitle>{t('microsTitle')}</SectionTitle>
            <MicrosPanel micros={micros} />
          </Section>
          <Section>
            <SectionTitle>{t('historyTitle')}</SectionTitle>
            <SectionLead>
              {summary.meal_count} {t('mealsInPeriod')}
            </SectionLead>
            <MealHistory
              meals={meals}
              onCreate={handleCreate}
              onUpdate={handleUpdate}
              onDelete={handleDelete}
              onReorder={handleReorder}
            />
          </Section>
        </>
      ) : null}
    </PageShell>
  );
}
