import { useState } from 'react';
import { useI18n } from '../../../i18n/I18nProvider';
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
} from '../styled-components/advice.styles';
import { parseAdviceBody } from '../utils/parseAdvice';
import type { DailyAdvice } from '../utils/types';

type Props = {
  advice: DailyAdvice | null;
  onAdviceChange?: (advice: DailyAdvice | null) => void;
  onUnauthorized?: () => void;
};

export function AdvicePanel({ advice, onAdviceChange, onUnauthorized }: Props) {
  const { t } = useI18n();
  const [generating, setGenerating] = useState(false);
  const [adviceError, setAdviceError] = useState<string | null>(null);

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

  return (
    <AdviceCard>
      <SectionLead>{t('adviceLead')}</SectionLead>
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
