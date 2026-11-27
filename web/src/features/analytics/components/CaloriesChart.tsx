import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import {
  ChartTooltipBox,
  ChartTooltipLabel,
  ChartTooltipRow,
  ChartTooltipTarget,
  ChartWrap,
} from '../styled-components/analytics.styles';
import { dayKeyInKyiv, formatDayLabel, formatNumber } from '../utils/format';
import type { DailyStat } from '../utils/types';
import type { DailyTargets } from '../../profile/utils/types';
import { useI18n } from '../../../i18n/I18nProvider';
import type { Locale, TranslationKey } from '../../../i18n/messages';

type Props = {
  daily: DailyStat[];
  targets?: DailyTargets | null;
};

type ChartPoint = DailyStat & {
  dayKey: string;
  label: string;
};

const SERIES: {
  key: keyof Pick<DailyStat, 'calories' | 'protein' | 'fat' | 'carbs'>;
  color: string;
  digits: number;
  targetKey: keyof Pick<DailyTargets, 'calories' | 'protein' | 'fat' | 'carbs'>;
  nameKey: 'chartCalories' | 'chartProtein' | 'chartFat' | 'chartCarbs';
  withGrams?: boolean;
}[] = [
  { key: 'calories', color: '#3ecf8e', digits: 0, targetKey: 'calories', nameKey: 'chartCalories' },
  {
    key: 'protein',
    color: '#8fd3ff',
    digits: 1,
    targetKey: 'protein',
    nameKey: 'chartProtein',
    withGrams: true,
  },
  {
    key: 'fat',
    color: '#f0b429',
    digits: 1,
    targetKey: 'fat',
    nameKey: 'chartFat',
    withGrams: true,
  },
  {
    key: 'carbs',
    color: '#c4a1ff',
    digits: 1,
    targetKey: 'carbs',
    nameKey: 'chartCarbs',
    withGrams: true,
  },
];

function ChartTooltipContent({
  active,
  label,
  payload,
  labels,
  targets,
  locale,
  t,
  gramsShort,
}: {
  active?: boolean;
  label?: string | number;
  payload?: ReadonlyArray<{ payload?: unknown }>;
  labels: Record<string, string>;
  targets?: DailyTargets | null;
  locale: Locale;
  t: (key: TranslationKey) => string;
  gramsShort: string;
}) {
  if (!active || !payload?.length) {
    return null;
  }

  const point = payload[0]?.payload as ChartPoint | undefined;
  const dayLabel = labels[String(label)] ?? String(label ?? '');

  return (
    <ChartTooltipBox>
      <ChartTooltipLabel>{dayLabel}</ChartTooltipLabel>
      {SERIES.map((series) => {
        const consumed = point?.[series.key];
        if (consumed == null || !Number.isFinite(consumed)) {
          return null;
        }
        const target = targets?.[series.targetKey];
        return (
          <ChartTooltipRow key={series.key} $color={series.color}>
            {t(series.nameKey)}: {formatNumber(consumed, series.digits, locale)}
            {target != null && target > 0 ? (
              <ChartTooltipTarget>
                /{formatNumber(target, series.digits, locale)}
              </ChartTooltipTarget>
            ) : null}
            {series.withGrams ? ` ${gramsShort}` : ''}
          </ChartTooltipRow>
        );
      })}
    </ChartTooltipBox>
  );
}

export function CaloriesChart({ daily, targets }: Props) {
  const { t, locale } = useI18n();
  const data = daily.map((item) => {
    const dayKey = dayKeyInKyiv(item.date);
    return {
      ...item,
      dayKey,
      label: formatDayLabel(item.date, locale),
    };
  });
  const labels = Object.fromEntries(data.map((item) => [item.dayKey, item.label]));

  return (
    <ChartWrap>
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={data}>
          <CartesianGrid stroke="rgba(232,242,236,0.12)" vertical={false} />
          <XAxis
            dataKey="dayKey"
            stroke="#9bb5a7"
            tickLine={false}
            axisLine={false}
            tickFormatter={(value: string) => labels[value] ?? value}
          />
          <YAxis yAxisId="kcal" stroke="#9bb5a7" tickLine={false} axisLine={false} width={48} />
          <YAxis
            yAxisId="grams"
            orientation="right"
            stroke="#9bb5a7"
            tickLine={false}
            axisLine={false}
            width={40}
          />
          <Tooltip
            content={({ active, label, payload }) => (
              <ChartTooltipContent
                active={active}
                label={label}
                payload={payload}
                labels={labels}
                targets={targets}
                locale={locale}
                t={t}
                gramsShort={t('gramsShort')}
              />
            )}
          />
          <Legend />
          {targets?.calories ? (
            <ReferenceLine
              yAxisId="kcal"
              y={targets.calories}
              stroke="#3ecf8e"
              strokeDasharray="6 4"
              strokeOpacity={0.75}
              label={{
                value: t('targetCalories'),
                fill: '#9bb5a7',
                fontSize: 11,
                position: 'insideTopRight',
              }}
            />
          ) : null}
          {targets?.protein ? (
            <ReferenceLine
              yAxisId="grams"
              y={targets.protein}
              stroke="#8fd3ff"
              strokeDasharray="6 4"
              strokeOpacity={0.75}
              label={{
                value: t('targetProtein'),
                fill: '#9bb5a7',
                fontSize: 11,
                position: 'insideTopRight',
              }}
            />
          ) : null}
          {targets?.fat ? (
            <ReferenceLine
              yAxisId="grams"
              y={targets.fat}
              stroke="#f0b429"
              strokeDasharray="6 4"
              strokeOpacity={0.75}
              label={{
                value: t('targetFat'),
                fill: '#9bb5a7',
                fontSize: 11,
                position: 'insideTopRight',
              }}
            />
          ) : null}
          {targets?.carbs ? (
            <ReferenceLine
              yAxisId="grams"
              y={targets.carbs}
              stroke="#c4a1ff"
              strokeDasharray="6 4"
              strokeOpacity={0.75}
              label={{
                value: t('targetCarbs'),
                fill: '#9bb5a7',
                fontSize: 11,
                position: 'insideTopRight',
              }}
            />
          ) : null}
          <Line
            yAxisId="kcal"
            type="monotone"
            dataKey="calories"
            name={t('chartCalories')}
            stroke="#3ecf8e"
            strokeWidth={2.5}
            dot={false}
          />
          <Line
            yAxisId="grams"
            type="monotone"
            dataKey="protein"
            name={t('chartProtein')}
            stroke="#8fd3ff"
            strokeWidth={2}
            dot={false}
          />
          <Line
            yAxisId="grams"
            type="monotone"
            dataKey="fat"
            name={t('chartFat')}
            stroke="#f0b429"
            strokeWidth={2}
            dot={false}
          />
          <Line
            yAxisId="grams"
            type="monotone"
            dataKey="carbs"
            name={t('chartCarbs')}
            stroke="#c4a1ff"
            strokeWidth={2}
            dot={false}
          />
        </LineChart>
      </ResponsiveContainer>
    </ChartWrap>
  );
}
