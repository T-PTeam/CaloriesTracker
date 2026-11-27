import {
  TotalAverage,
  TotalBlock,
  TotalLabel,
  TotalsGrid,
  TotalsMeta,
  TotalsWrap,
  TotalTarget,
  TotalValue,
} from '../styled-components/analytics.styles';
import { computePeriodAverages, formatNumber } from '../utils/format';
import type { StatsSummary } from '../utils/types';
import type { DailyTargets } from '../../profile/utils/types';
import { useI18n } from '../../../i18n/I18nProvider';

type Props = {
  summary: StatsSummary;
  targets?: DailyTargets | null;
};

export function TotalsRow({ summary, targets }: Props) {
  const { t } = useI18n();
  const averages = computePeriodAverages(summary);

  return (
    <TotalsWrap>
      <TotalsMeta>{t('perDayNote')}</TotalsMeta>
      <TotalsGrid>
        <TotalBlock>
          <TotalLabel>{t('calories')}</TotalLabel>
          <TotalValue>
            {formatNumber(averages.calories)}
            {targets ? <TotalTarget>/{formatNumber(targets.calories)}</TotalTarget> : null}
          </TotalValue>
          <TotalAverage>
            {formatNumber(summary.total_calories)} {t('periodTotal')} · {averages.days}{' '}
            {t('loggedDays')}
          </TotalAverage>
        </TotalBlock>
        <TotalBlock>
          <TotalLabel>{t('protein')}</TotalLabel>
          <TotalValue>
            {formatNumber(averages.protein, 1)}
            {targets ? <TotalTarget>/{formatNumber(targets.protein, 1)}</TotalTarget> : null}{' '}
            {t('gramsShort')}
          </TotalValue>
          <TotalAverage>
            {formatNumber(summary.total_protein, 1)} {t('gramsShort')} {t('periodTotal')}
          </TotalAverage>
        </TotalBlock>
        <TotalBlock>
          <TotalLabel>{t('fat')}</TotalLabel>
          <TotalValue>
            {formatNumber(averages.fat, 1)}
            {targets ? <TotalTarget>/{formatNumber(targets.fat, 1)}</TotalTarget> : null}{' '}
            {t('gramsShort')}
          </TotalValue>
          <TotalAverage>
            {formatNumber(summary.total_fat, 1)} {t('gramsShort')} {t('periodTotal')}
          </TotalAverage>
        </TotalBlock>
        <TotalBlock>
          <TotalLabel>{t('carbs')}</TotalLabel>
          <TotalValue>
            {formatNumber(averages.carbs, 1)}
            {targets ? <TotalTarget>/{formatNumber(targets.carbs, 1)}</TotalTarget> : null}{' '}
            {t('gramsShort')}
          </TotalValue>
          <TotalAverage>
            {formatNumber(summary.total_carbs, 1)} {t('gramsShort')} {t('periodTotal')}
          </TotalAverage>
        </TotalBlock>
      </TotalsGrid>
    </TotalsWrap>
  );
}
