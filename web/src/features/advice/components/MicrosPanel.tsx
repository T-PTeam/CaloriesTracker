import { useEffect, useMemo, useState } from 'react';
import { useI18n } from '../../../i18n/I18nProvider';
import { formatDayLabel, formatNumber, todayKeyInKyiv } from '../../analytics/utils/format';
import { SectionLead, StatusText } from '../../analytics/styled-components/analytics.styles';
import {
  DayChip,
  DayChipMeta,
  DayStrip,
  DetailBox,
  Fill,
  FilterChip,
  FilterRow,
  MicrosCard,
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
import { NUTRIENT_ORDER, nutrientLabel, nutrientLabelFull } from '../utils/nutrients';
import { daySummary, microRatio, microStatus, nutrientGroup } from '../utils/status';
import type { MicroNutrientStat, MicroStatsSummary } from '../utils/types';

type Props = {
  micros: MicroStatsSummary | null;
};

type FilterKey = 'all' | 'gaps' | 'vitamins' | 'minerals';

type NutrientRowData = {
  key: string;
  stat: MicroNutrientStat;
  status: ReturnType<typeof microStatus>;
  ratio: number;
};

export function MicrosPanel({ micros }: Props) {
  const { t, locale } = useI18n();
  const [selectedDay, setSelectedDay] = useState('');
  const [filter, setFilter] = useState<FilterKey>('gaps');
  const [openKey, setOpenKey] = useState<string | null>(null);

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

  if (!days.length) {
    return (
      <MicrosCard>
        <StatusText>{t('microsEmpty')}</StatusText>
      </MicrosCard>
    );
  }

  return (
    <MicrosCard>
      <SectionLead>{t('microsLead')}</SectionLead>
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
            {formatDayLabel(activeDay.date, locale)} · {summary.low} {t('microsLow')} · {summary.ok}{' '}
            {t('microsOk')}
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
                const pct = stat.target > 0 ? Math.round((stat.consumed / stat.target) * 100) : 0;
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
                        {nutrientLabelFull(key, locale)}: {formatNumber(stat.consumed, 1, locale)} /{' '}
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
    </MicrosCard>
  );
}
