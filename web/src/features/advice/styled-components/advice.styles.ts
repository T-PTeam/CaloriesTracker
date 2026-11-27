import styled from 'styled-components';
import { theme } from '../../analytics/styled-components/analytics.styles';

export const AdviceCard = styled.aside`
  padding: 1rem 0 1.25rem;
  border-top: 1px solid ${theme.colors.line};
`;

export const MicrosCard = styled.div`
  padding: 0.25rem 0 0.5rem;
`;

export const DayStrip = styled.div`
  display: flex;
  flex-wrap: nowrap;
  gap: 0.45rem;
  margin-bottom: 0.85rem;
  overflow-x: auto;
  padding-bottom: 0.35rem;
  scrollbar-width: thin;
`;

export const DayChip = styled.button<{ $active?: boolean }>`
  border: 1px solid ${({ $active }) => ($active ? theme.colors.accent : theme.colors.line)};
  background: ${({ $active }) => ($active ? theme.colors.accentSoft : theme.colors.bgElevated)};
  color: ${theme.colors.ink};
  border-radius: 0.45rem;
  padding: 0.45rem 0.6rem;
  cursor: pointer;
  font-size: 0.78rem;
  display: grid;
  gap: 0.25rem;
  justify-items: start;
  min-width: 4.5rem;

  &:hover,
  &:focus-visible {
    border-color: ${theme.colors.accent};
  }
`;

export const DayChipMeta = styled.span`
  display: flex;
  gap: 0.35rem;
  align-items: center;
  font-size: 0.68rem;
  color: ${theme.colors.muted};
`;

export const StatusDot = styled.span<{ $tone: 'low' | 'ok' | 'high' }>`
  width: 0.45rem;
  height: 0.45rem;
  border-radius: 999px;
  background: ${({ $tone }) =>
    $tone === 'low' ? '#f0b429' : $tone === 'high' ? '#8fd3ff' : theme.colors.accent};
`;

export const FilterRow = styled.div`
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  margin-bottom: 0.85rem;
`;

export const FilterChip = styled.button<{ $active?: boolean }>`
  border: 1px solid ${({ $active }) => ($active ? theme.colors.accent : theme.colors.line)};
  background: ${({ $active }) => ($active ? theme.colors.accentSoft : 'transparent')};
  color: ${theme.colors.ink};
  border-radius: 999px;
  padding: 0.28rem 0.65rem;
  cursor: pointer;
  font-size: 0.75rem;

  &:hover,
  &:focus-visible {
    border-color: ${theme.colors.accent};
  }
`;

export const SummaryLine = styled.p`
  margin: 0 0 0.75rem;
  color: ${theme.colors.muted};
  font-size: 0.82rem;
`;

export const NutrientList = styled.div`
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(10rem, 1fr));
  gap: 0.65rem 0.85rem;
  margin-bottom: 0.5rem;
`;

export const NutrientCell = styled.div<{ $open?: boolean }>`
  min-width: 0;
  ${({ $open }) => ($open ? 'grid-column: 1 / -1;' : '')}
`;

export const NutrientRow = styled.button`
  display: grid;
  gap: 0.28rem;
  width: 100%;
  border: 0;
  background: transparent;
  color: inherit;
  text-align: left;
  padding: 0.15rem 0;
  cursor: pointer;
  border-radius: 0.35rem;

  &:hover .nutrient-track,
  &:focus-visible .nutrient-track {
    outline: 1px solid ${theme.colors.accent};
  }
`;

export const NutrientTop = styled.div`
  display: flex;
  justify-content: space-between;
  gap: 0.25rem;
  align-items: baseline;
  flex-wrap: wrap;
`;

export const NutrientName = styled.span`
  font-size: 0.78rem;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: ${theme.colors.ink};
`;

export const NutrientValue = styled.span<{ $tone: 'low' | 'ok' | 'high' | 'empty' }>`
  font-size: 0.68rem;
  font-variant-numeric: tabular-nums;
  color: ${({ $tone }) =>
    $tone === 'low'
      ? '#f0b429'
      : $tone === 'high'
        ? '#8fd3ff'
        : $tone === 'ok'
          ? theme.colors.accent
          : theme.colors.muted};
  white-space: nowrap;
`;

export const Track = styled.div.attrs({ className: 'nutrient-track' })`
  height: 0.45rem;
  border-radius: 999px;
  background: rgba(232, 242, 236, 0.08);
  overflow: hidden;
`;

export const Fill = styled.div<{ $ratio: number; $tone: 'low' | 'ok' | 'high' | 'empty' }>`
  height: 100%;
  width: ${({ $ratio }) => `${Math.max(0, Math.min($ratio / 1.25, 1)) * 100}%`};
  border-radius: inherit;
  background: ${({ $tone }) =>
    $tone === 'low'
      ? '#f0b429'
      : $tone === 'high'
        ? '#8fd3ff'
        : $tone === 'ok'
          ? theme.colors.accent
          : theme.colors.muted};
  transition: width 0.25s ease;
`;

export const DetailBox = styled.div`
  margin-top: 0.35rem;
  padding: 0.55rem 0.65rem;
  border: 1px solid ${theme.colors.line};
  border-radius: 0.45rem;
  background: ${theme.colors.bgElevated};
  color: ${theme.colors.muted};
  font-size: 0.78rem;
  line-height: 1.4;
`;

export const AdviceBlock = styled.div`
  margin: 0;
  color: ${theme.colors.ink};
`;

export const AdviceHeadline = styled.p`
  margin: 0 0 0.55rem;
  font-family: ${theme.fonts.display};
  font-size: 1.05rem;
  font-weight: 600;
  line-height: 1.35;
`;

export const AdviceList = styled.ul`
  margin: 0;
  padding: 0 0 0 1.1rem;
  display: grid;
  gap: 0.45rem;
`;

export const AdviceItem = styled.li`
  font-size: 0.92rem;
  line-height: 1.45;
  color: ${theme.colors.ink};
`;
