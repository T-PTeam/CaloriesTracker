import { useEffect, useMemo, useState } from 'react';
import { useI18n } from '../../../i18n/I18nProvider';
import { formatDayLabel, formatNumber, todayKeyInKyiv } from '../../analytics/utils/format';
import {
  ActionRow,
  SectionLead,
  SmallButton,
  StatusText,
} from '../../analytics/styled-components/analytics.styles';
import { generateAdvice } from '../apiService/adviceApi';
import {
  AdviceBlock,
  AdviceCard,
  AdviceHeadline,
  AdviceItem,
  AdviceList,
  DayChip,
  DayChipMeta,
  DayStrip,
  DetailBox,
  Fill,
  FilterChip,
  FilterRow,
  NutrientCell,
  NutrientList,
  NutrientName,
  NutrientRow,
  NutrientTop,
  NutrientValue,
  StatusDot,
  SummaryLine,
  Track,
} from '../styled-components/advice.styles';
import { parseAdviceBody } from '../utils/parseAdvice';
import { NUTRIENT_ORDER, nutrientLabel, nutrientLabelFull } from '../utils/nutrients';
import { daySummary, microRatio, microStatus, nutrientGroup } from '../utils/status';
import type { DailyAdvice, MicroNutrientStat, MicroStatsSummary } from '../utils/types';

type Props = {
  micros: MicroStatsSummary | null;
  advice: DailyAdvice | null;
  onAdviceChange?: (advice: DailyAdvice | null) => void;
  onUnauthorized?: () => void;
};

type FilterKey = 'all' | 'gaps' | 'vitamins' | 'minerals';

type NutrientRowData = {
  key: string;
  stat: MicroNutrientStat;
  status: ReturnType<typeof microStatus>;
  ratio: number;
};

export function AdvicePanel({ micros, advice, onAdviceChange, onUnauthorized }: Props) {
  const { t, locale } = useI18n();
  const [selectedDay, setSelectedDay] = useState('');
  const [filter, setFilter] = useState<FilterKey>('gaps');
  const [openKey, setOpenKey] = useState<string | null>(null);
  const [generating, setGenerating] = useState(false);
  const [adviceError, setAdviceError] = useState<string | null>(null);

  const days = micros?.daily ?? [];
  const dayKeys = days.map((day) => day.day).join('|');

  useEffect(() => {
    if (!days.length) {
      setSelectedDay('');
      return;
    }
    const today = todayKeyInKyiv();
    const hasToday = days.some((day) => day.day === today);
    const withLogs = [...days].reverse().find((day) => {
      const summary = daySummary(day);
      return summary.low + summary.ok + summary.high > 0;
    });
    setSelectedDay((current) => {
      if (current && days.some((day) => day.day === current)) {
        return current;
      }
      return hasToday ? today : (withLogs?.day ?? days[days.length - 1].day);
    });
    setOpenKey(null);
  }, [dayKeys]);

  const activeDay = useMemo(
    () => days.find((day) => day.day === selectedDay) ?? days[days.length - 1] ?? null,
    [days, selectedDay],
  );

  const summary = activeDay ? daySummary(activeDay) : { low: 0, ok: 0, high: 0 };
  const parsedAdvice = advice?.body ? parseAdviceBody(advice.body) : null;

  async function handleRefreshAdvice() {
    setAdviceError(null);
    setGenerating(true);
    try {
      const response = await generateAdvice();
      onAdviceChange?.(response.advice);
    } catch (err) {
      const message = err instanceof Error ? err.message : t('adviceRefreshFailed');
      setAdviceError(message);
      if (message.includes('unauthorized')) {
        onUnauthorized?.();
      }
    } finally {
      setGenerating(false);
    }
  }

  const rows = useMemo(() => {
    if (!activeDay) {
      return [] as NutrientRowData[];
    }
    const out: NutrientRowData[] = [];
    for (const key of NUTRIENT_ORDER) {
      const stat = activeDay.nutrients[key];
      if (!stat) {
        continue;
      }
      const status = microStatus(stat);
      const group = nutrientGroup(key);
      if (filter === 'gaps' && status !== 'low') {
        continue;
      }
      if (filter === 'vitamins' && group !== 'vitamins') {
        continue;
      }
      if (filter === 'minerals' && group !== 'minerals') {
        continue;
      }
      out.push({ key, stat, status, ratio: microRatio(stat) });
    }
    return out;
  }, [activeDay, filter]);

  return (
    <AdviceCard>
      <SectionLead>{t('adviceLead')}</SectionLead>
      {days.length > 0 ? (
        <>
          <DayStrip>
            {days.map((day) => {
              const stats = daySummary(day);
              const active = day.day === (activeDay?.day ?? '');
              return (
                <DayChip
                  key={day.day}
                  type="button"
                  $active={active}
                  onClick={() => {
                    setSelectedDay(day.day);
                    setOpenKey(null);
                  }}
                >
                  {formatDayLabel(day.date, locale)}
                  <DayChipMeta>
                    {stats.low > 0 ? (
                      <>
                        <StatusDot $tone="low" />
                        {stats.low}
                      </>
                    ) : (
                      <>
                        <StatusDot $tone="ok" />
                        {stats.ok}
                      </>
                    )}
                  </DayChipMeta>
                </DayChip>
              );
            })}
          </DayStrip>

          {activeDay ? (
            <>
              <SummaryLine>
                {formatDayLabel(activeDay.date, locale)} · {summary.low} {t('microsLow')} ·{' '}
                {summary.ok} {t('microsOk')}
                {summary.high > 0 ? ` · ${summary.high} ${t('microsHigh')}` : ''}
              </SummaryLine>

              <FilterRow>
                {(
                  [
                    ['gaps', t('microsFilterGaps')],
                    ['all', t('microsFilterAll')],
                    ['vitamins', t('microsFilterVitamins')],
                    ['minerals', t('microsFilterMinerals')],
                  ] as const
                ).map(([key, label]) => (
                  <FilterChip
                    key={key}
                    type="button"
                    $active={filter === key}
                    onClick={() => setFilter(key)}
                  >
                    {label}
                  </FilterChip>
                ))}
              </FilterRow>

              {rows.length > 0 ? (
                <NutrientList>
                  {rows.map(({ key, stat, status, ratio }) => {
                    const open = openKey === key;
                    const pct =
                      stat.target > 0 ? Math.round((stat.consumed / stat.target) * 100) : 0;
                    return (
                      <NutrientCell key={key} $open={open}>
                        <NutrientRow
                          type="button"
                          onClick={() => setOpenKey(open ? null : key)}
                          aria-expanded={open}
                        >
                          <NutrientTop>
                            <NutrientName title={nutrientLabelFull(key, locale)}>
                              {nutrientLabel(key, locale)}
                            </NutrientName>
                            <NutrientValue $tone={status}>
                              {formatNumber(stat.consumed, 1, locale)}/
                              {formatNumber(stat.target, 1, locale)} {stat.unit}
                            </NutrientValue>
                          </NutrientTop>
                          <Track>
                            <Fill $ratio={ratio} $tone={status} />
                          </Track>
                        </NutrientRow>
                        {open ? (
                          <DetailBox>
                            {nutrientLabelFull(key, locale)}:{' '}
                            {formatNumber(stat.consumed, 1, locale)} /{' '}
                            {formatNumber(stat.target, 1, locale)} {stat.unit} ({pct}%)
                          </DetailBox>
                        ) : null}
                      </NutrientCell>
                    );
                  })}
                </NutrientList>
              ) : (
                <StatusText>{t('microsFilterEmpty')}</StatusText>
              )}
            </>
          ) : null}
        </>
      ) : (
        <StatusText>{t('microsEmpty')}</StatusText>
      )}
      <ActionRow>
        <SmallButton type="button" disabled={generating} onClick={() => void handleRefreshAdvice()}>
          {generating ? t('adviceRefreshing') : t('adviceRefresh')}
        </SmallButton>
      </ActionRow>
      {adviceError ? <StatusText $error>{adviceError}</StatusText> : null}
      {parsedAdvice && parsedAdvice.points.length > 0 ? (
        <AdviceBlock>
          {parsedAdvice.headline ? <AdviceHeadline>{parsedAdvice.headline}</AdviceHeadline> : null}
          <AdviceList>
            {parsedAdvice.points.map((point) => (
              <AdviceItem key={point}>{point}</AdviceItem>
            ))}
          </AdviceList>
        </AdviceBlock>
      ) : (
        <StatusText>{t('adviceEmpty')}</StatusText>
      )}
    </AdviceCard>
  );
}
