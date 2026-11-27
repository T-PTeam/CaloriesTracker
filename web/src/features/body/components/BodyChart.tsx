import {
  CartesianGrid,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { theme } from '../../analytics/styled-components/analytics.styles';
import { ChartWrap } from '../styled-components/body.styles';
import type { BodyMeasurement } from '../utils/types';

type BodyChartProps = {
  measurements: BodyMeasurement[];
  weightLabel: string;
  fatLabel: string;
};

function dayLabel(iso: string): string {
  return iso.slice(0, 10);
}

export function BodyChart({ measurements, weightLabel, fatLabel }: BodyChartProps) {
  const data = measurements.map((item) => ({
    day: dayLabel(item.recorded_at),
    weight: item.weight_kg ?? null,
    fat: item.body_fat_pct ?? null,
  }));

  return (
    <ChartWrap>
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={data}>
          <CartesianGrid stroke={theme.colors.line} strokeDasharray="3 6" />
          <XAxis dataKey="day" stroke={theme.colors.muted} tick={{ fontSize: 12 }} />
          <YAxis yAxisId="weight" stroke={theme.colors.muted} tick={{ fontSize: 12 }} width={40} />
          <YAxis
            yAxisId="fat"
            orientation="right"
            stroke={theme.colors.muted}
            tick={{ fontSize: 12 }}
            width={36}
          />
          <Tooltip
            contentStyle={{
              background: theme.colors.bgElevated,
              border: `1px solid ${theme.colors.line}`,
              color: theme.colors.ink,
            }}
          />
          <Legend />
          <Line
            yAxisId="weight"
            type="monotone"
            dataKey="weight"
            name={weightLabel}
            stroke={theme.colors.accent}
            strokeWidth={2}
            dot={false}
            connectNulls
          />
          <Line
            yAxisId="fat"
            type="monotone"
            dataKey="fat"
            name={fatLabel}
            stroke="#7ec8ff"
            strokeWidth={2}
            dot={false}
            connectNulls
          />
        </LineChart>
      </ResponsiveContainer>
    </ChartWrap>
  );
}
