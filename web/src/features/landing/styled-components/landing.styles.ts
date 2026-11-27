import styled, { keyframes } from 'styled-components';
import { theme } from '../../analytics/styled-components/analytics.styles';

const rise = keyframes`
  from {
    opacity: 0;
    transform: translateY(18px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
`;

const drift = keyframes`
  0%,
  100% {
    transform: translate3d(0, 0, 0);
  }
  50% {
    transform: translate3d(0, -10px, 0);
  }
`;

const glowPulse = keyframes`
  0%,
  100% {
    opacity: 0.45;
  }
  50% {
    opacity: 0.8;
  }
`;

export const LandingShell = styled.div`
  position: relative;
  overflow-x: clip;
`;

export const TopBar = styled.header`
  width: min(1120px, calc(100% - 2rem));
  margin: 0 auto;
  padding: 1.25rem 0 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  position: relative;
  z-index: 2;
`;

export const BrandLink = styled.a`
  color: inherit;
  text-decoration: none;
  font-family: ${theme.fonts.display};
  font-size: 1.2rem;
  font-weight: 600;
  letter-spacing: -0.02em;
`;

export const Nav = styled.nav`
  display: flex;
  gap: 0.75rem;
  align-items: center;
`;

export const NavLink = styled.a`
  color: ${theme.colors.muted};
  text-decoration: none;

  &:hover {
    color: ${theme.colors.ink};
  }
`;

export const NavButton = styled.a`
  color: ${theme.colors.bg};
  background: ${theme.colors.accent};
  text-decoration: none;
  border-radius: 0.55rem;
  padding: 0.45rem 0.9rem;
  font-weight: 600;
`;

export const HeroStage = styled.section`
  position: relative;
  display: grid;
  align-items: center;
  padding: 1.75rem 0 2.25rem;
  isolation: isolate;

  &::before {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -2;
    background:
      radial-gradient(900px 520px at 12% 18%, #1f6b4a66, transparent 58%),
      radial-gradient(700px 480px at 88% 12%, #3ecf8e33, transparent 52%),
      linear-gradient(165deg, #0a1410 0%, #12201a 48%, #0d1814 100%);
  }

  &::after {
    content: '';
    position: absolute;
    inset: 8% 5% auto auto;
    width: min(36vw, 28rem);
    height: min(36vw, 28rem);
    border-radius: 50%;
    background: radial-gradient(circle, #3ecf8e44, transparent 68%);
    filter: blur(18px);
    animation: ${glowPulse} 7s ease-in-out infinite;
    z-index: -1;
    pointer-events: none;
  }
`;

export const HeroInner = styled.div`
  width: min(1120px, calc(100% - 2rem));
  margin: 0 auto;
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  gap: clamp(1.5rem, 4vw, 3.5rem);
  align-items: center;

  @media (max-width: 900px) {
    grid-template-columns: 1fr;
  }
`;

export const HeroCopy = styled.div`
  display: grid;
  gap: 1rem;
  animation: ${rise} 0.7s ease both;
`;

export const HeroBrand = styled.p`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: clamp(2.6rem, 6.5vw, 4.2rem);
  font-weight: 600;
  letter-spacing: -0.04em;
  line-height: 0.95;
`;

export const HeroTitle = styled.h1`
  margin: 0;
  font-family: ${theme.fonts.body};
  font-size: clamp(1.2rem, 2.4vw, 1.55rem);
  font-weight: 500;
  letter-spacing: -0.01em;
  line-height: 1.35;
  color: ${theme.colors.ink};
`;

export const HeroLead = styled.p`
  margin: 0;
  max-width: 34rem;
  color: ${theme.colors.muted};
  font-size: 1.05rem;
  line-height: 1.55;
`;

export const CtaRow = styled.div`
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-top: 0.35rem;
  animation: ${rise} 0.85s ease both;
`;

export const PrimaryCta = styled.a`
  color: ${theme.colors.bg};
  background: ${theme.colors.accent};
  text-decoration: none;
  border-radius: 0.55rem;
  padding: 0.8rem 1.2rem;
  font-weight: 600;
  transition: transform 0.2s ease;

  &:hover {
    transform: translateY(-2px);
  }
`;

export const SecondaryCta = styled.a`
  color: ${theme.colors.ink};
  border: 1px solid ${theme.colors.line};
  text-decoration: none;
  border-radius: 0.55rem;
  padding: 0.8rem 1.2rem;
  transition:
    border-color 0.2s ease,
    transform 0.2s ease;

  &:hover {
    border-color: ${theme.colors.accent};
    transform: translateY(-2px);
  }
`;

export const HeroVisual = styled.div`
  position: relative;
  min-height: 16rem;
  animation: ${rise} 0.9s ease both;

  @media (max-width: 900px) {
    min-height: 14rem;
    order: -1;
  }
`;

export const VisualGlow = styled.div`
  position: absolute;
  inset: 12% 8% 8% 18%;
  border-radius: 40% 60% 55% 45%;
  background:
    radial-gradient(circle at 30% 30%, #3ecf8e55, transparent 55%),
    radial-gradient(circle at 70% 60%, #1f6b4a66, transparent 60%);
  filter: blur(8px);
  animation: ${drift} 8s ease-in-out infinite;
`;

export const VisualStage = styled.div`
  position: relative;
  display: grid;
  gap: 0.85rem;
  padding: 1.5rem 0 1rem 1rem;
`;

export const ChatBubble = styled.div<{ $delay?: string }>`
  justify-self: start;
  max-width: 18rem;
  padding: 0.85rem 1rem;
  border-radius: 1.1rem 1.1rem 1.1rem 0.35rem;
  background: linear-gradient(145deg, #1b3228, #15261f);
  border: 1px solid ${theme.colors.line};
  color: ${theme.colors.ink};
  font-size: 0.95rem;
  line-height: 1.4;
  animation: ${rise} 0.8s ease both;
  animation-delay: ${({ $delay }) => $delay ?? '0s'};
`;

export const ReplyBubble = styled.div<{ $delay?: string }>`
  justify-self: end;
  max-width: 17rem;
  padding: 0.9rem 1rem;
  border-radius: 1.1rem 1.1rem 0.35rem 1.1rem;
  background: linear-gradient(145deg, #1f6b4a, #174f38);
  border: 1px solid rgba(62, 207, 142, 0.35);
  color: ${theme.colors.ink};
  font-size: 0.92rem;
  line-height: 1.4;
  animation: ${rise} 0.9s ease both;
  animation-delay: ${({ $delay }) => $delay ?? '0.12s'};
`;

export const MacroStrip = styled.div<{ $delay?: string }>`
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.55rem;
  margin-top: 0.35rem;
  animation: ${rise} 1s ease both;
  animation-delay: ${({ $delay }) => $delay ?? '0.2s'};

  @media (max-width: 520px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
`;

export const MacroCell = styled.div`
  padding: 0.65rem 0.55rem;
  border-top: 1px solid ${theme.colors.line};
`;

export const MacroLabel = styled.p`
  margin: 0 0 0.2rem;
  color: ${theme.colors.muted};
  font-size: 0.72rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
`;

export const MacroValue = styled.p`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: 1.15rem;
  letter-spacing: -0.02em;
`;

export const BelowFold = styled.div`
  width: min(1120px, calc(100% - 2rem));
  margin: 0 auto;
  padding: 0.5rem 0 3.5rem;
  display: grid;
  gap: 2.75rem;
  animation: ${rise} 0.7s ease both;
`;

export const ContentSection = styled.section`
  display: grid;
  gap: 0.85rem;
`;

export const SectionHeading = styled.h2`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: clamp(1.55rem, 3vw, 2rem);
  font-weight: 600;
`;

export const SectionLead = styled.p`
  margin: 0;
  max-width: 40rem;
  color: ${theme.colors.muted};
  line-height: 1.55;
`;

export const FeatureList = styled.ul`
  margin: 0.35rem 0 0;
  padding: 0;
  list-style: none;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;

  @media (max-width: 800px) {
    grid-template-columns: 1fr;
  }
`;

export const FeatureItem = styled.li`
  padding: 1rem 0 0;
  border-top: 1px solid ${theme.colors.line};
  display: grid;
  gap: 0.4rem;
`;

export const FeatureTitle = styled.h3`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: 1.15rem;
  font-weight: 600;
`;

export const FeatureText = styled.p`
  margin: 0;
  color: ${theme.colors.muted};
  line-height: 1.5;
  font-size: 0.95rem;
`;

export const SisterList = styled.div`
  display: grid;
  gap: 0;
  margin-top: 0.35rem;
`;

export const SisterLink = styled.a`
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 0.75rem 1.25rem;
  align-items: baseline;
  padding: 1.1rem 0;
  border-top: 1px solid ${theme.colors.line};
  color: inherit;
  text-decoration: none;
  transition: color 0.2s ease;

  &:last-child {
    border-bottom: 1px solid ${theme.colors.line};
  }

  &:hover {
    color: ${theme.colors.accent};
  }
`;

export const SisterName = styled.span`
  font-family: ${theme.fonts.display};
  font-size: 1.25rem;
  font-weight: 600;
`;

export const SisterMeta = styled.span`
  color: ${theme.colors.muted};
  font-size: 0.95rem;
  line-height: 1.45;
  grid-column: 1 / -1;
`;

export const SisterAction = styled.span`
  color: ${theme.colors.accent};
  font-size: 0.9rem;
  white-space: nowrap;
`;

export const Steps = styled.ol`
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1rem;

  @media (max-width: 800px) {
    grid-template-columns: 1fr;
  }
`;

export const Step = styled.li`
  padding: 1.1rem 0 0;
  border-top: 1px solid ${theme.colors.line};
  line-height: 1.5;
  color: ${theme.colors.ink};
`;

export const StepIndex = styled.span`
  display: block;
  margin-bottom: 0.45rem;
  color: ${theme.colors.accent};
  font-family: ${theme.fonts.display};
  font-size: 1.25rem;
`;

export const Disclaimer = styled.p`
  margin: 1.75rem 0 0;
  color: ${theme.colors.muted};
  font-size: 0.92rem;
  max-width: 42rem;
  line-height: 1.5;
`;

export const SiteFooterBar = styled.footer`
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  margin-top: 2.5rem;
  padding: 1.25rem 0 0;
  border-top: 1px solid ${theme.colors.line};
  color: ${theme.colors.muted};
`;

export const FooterLink = styled.a`
  color: inherit;
  text-decoration: none;

  &:hover {
    color: ${theme.colors.ink};
  }
`;

export const LegalShell = styled.div`
  width: min(800px, calc(100% - 2rem));
  margin: 0 auto;
  padding: 1.25rem 0 4rem;
`;

export const LegalArticle = styled.article`
  display: grid;
  gap: 1rem;
`;

export const LegalTitle = styled.h1`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: clamp(2rem, 4vw, 3rem);
`;

export const LegalBody = styled.p`
  margin: 0;
  white-space: pre-line;
  line-height: 1.55;
  color: ${theme.colors.ink};
`;

export const CookieBar = styled.div`
  position: fixed;
  left: 1rem;
  right: 1rem;
  bottom: 1rem;
  z-index: 20;
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
  padding: 0.9rem 1rem;
  border-radius: 1rem;
  border: 1px solid ${theme.colors.line};
  background: ${theme.colors.bgElevated};
`;

export const CookieActions = styled.div`
  display: flex;
  gap: 0.5rem;
`;

export const CookieButton = styled.button`
  border: 0;
  border-radius: 0.55rem;
  padding: 0.45rem 0.85rem;
  cursor: pointer;
  background: ${theme.colors.accent};
  color: ${theme.colors.bg};
  font-weight: 600;
`;

export const CookieGhost = styled.button`
  border: 1px solid ${theme.colors.line};
  border-radius: 0.55rem;
  padding: 0.45rem 0.85rem;
  cursor: pointer;
  background: transparent;
  color: ${theme.colors.ink};
`;

export const OnboardCard = styled.aside`
  width: min(520px, calc(100% - 2rem));
  margin: 1rem auto 0;
  padding: 1rem 1.1rem;
  border: 1px solid ${theme.colors.line};
  border-radius: 1rem;
  background: ${theme.colors.bgElevated};
`;

export const OnboardTitle = styled.h2`
  margin: 0 0 0.6rem;
  font-size: 1.1rem;
`;

export const OnboardList = styled.ul`
  margin: 0 0 0.8rem;
  padding-left: 1.1rem;
  color: ${theme.colors.muted};
`;
