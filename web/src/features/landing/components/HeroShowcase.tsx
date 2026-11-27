import { useI18n } from '../../../i18n/I18nProvider';
import {
  ChatBubble,
  MacroCell,
  MacroLabel,
  MacroStrip,
  MacroValue,
  ReplyBubble,
  VisualGlow,
  VisualStage,
  HeroVisual,
} from '../styled-components/landing.styles';

export function HeroShowcase() {
  const { t } = useI18n();

  return (
    <HeroVisual aria-hidden="true">
      <VisualGlow />
      <VisualStage>
        <ChatBubble $delay="0.05s">{t('heroDemoMeal')}</ChatBubble>
        <ReplyBubble $delay="0.18s">{t('heroDemoReply')}</ReplyBubble>
        <MacroStrip $delay="0.28s">
          <MacroCell>
            <MacroLabel>{t('calories')}</MacroLabel>
            <MacroValue>960</MacroValue>
          </MacroCell>
          <MacroCell>
            <MacroLabel>{t('protein')}</MacroLabel>
            <MacroValue>54 {t('gramsShort')}</MacroValue>
          </MacroCell>
          <MacroCell>
            <MacroLabel>{t('fat')}</MacroLabel>
            <MacroValue>38 {t('gramsShort')}</MacroValue>
          </MacroCell>
          <MacroCell>
            <MacroLabel>{t('carbs')}</MacroLabel>
            <MacroValue>82 {t('gramsShort')}</MacroValue>
          </MacroCell>
        </MacroStrip>
      </VisualStage>
    </HeroVisual>
  );
}
