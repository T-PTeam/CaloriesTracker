import styled from 'styled-components';
import { theme } from '../../analytics/styled-components/analytics.styles';

export const LandingShell = styled.div`
  width: min(960px, calc(100% - 2rem));
  margin: 0 auto;
  padding: 1.25rem 0 4rem;
`;

export const TopBar = styled.header`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 3rem;
`;

export const BrandLink = styled.a`
  color: inherit;
  text-decoration: none;
  font-family: ${theme.fonts.display};
  font-size: 1.35rem;
`;

export const Nav = styled.nav`
  display: flex;
  gap: 0.75rem;
  align-items: center;
`;

export const NavLink = styled.a`
  color: ${theme.colors.muted};
  text-decoration: none;
`;

export const NavButton = styled.a`
  color: ${theme.colors.bg};
  background: ${theme.colors.accent};
  text-decoration: none;
  border-radius: 999px;
  padding: 0.45rem 0.9rem;
  font-weight: 600;
`;

export const Hero = styled.section`
  display: grid;
  gap: 1rem;
  margin-bottom: 2.5rem;
`;

export const HeroTitle = styled.h1`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: clamp(2.4rem, 6vw, 4rem);
  letter-spacing: -0.03em;
  line-height: 1.05;
`;

export const HeroLead = styled.p`
  margin: 0;
  max-width: 38rem;
  color: ${theme.colors.muted};
  font-size: 1.15rem;
  line-height: 1.5;
`;

export const CtaRow = styled.div`
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-top: 0.5rem;
`;

export const PrimaryCta = styled.a`
  color: ${theme.colors.bg};
  background: ${theme.colors.accent};
  text-decoration: none;
  border-radius: 999px;
  padding: 0.7rem 1.1rem;
  font-weight: 600;
`;

export const SecondaryCta = styled.a`
  color: ${theme.colors.ink};
  border: 1px solid ${theme.colors.line};
  text-decoration: none;
  border-radius: 999px;
  padding: 0.7rem 1.1rem;
`;

export const Steps = styled.ol`
  margin: 0;
  padding: 0;
  list-style: none;
  display: grid;
  gap: 0.85rem;
`;

export const Step = styled.li`
  padding: 1rem 1.1rem;
  border: 1px solid ${theme.colors.line};
  border-radius: 1rem;
  background: ${theme.colors.bgElevated};
  line-height: 1.45;
`;

export const Disclaimer = styled.p`
  margin: 1.5rem 0 0;
  color: ${theme.colors.muted};
  font-size: 0.92rem;
`;

export const SiteFooterBar = styled.footer`
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  margin-top: 3rem;
  padding-top: 1.25rem;
  border-top: 1px solid ${theme.colors.line};
  color: ${theme.colors.muted};
`;

export const FooterLink = styled.a`
  color: inherit;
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
  border-radius: 999px;
  padding: 0.45rem 0.85rem;
  cursor: pointer;
  background: ${theme.colors.accent};
  color: ${theme.colors.bg};
  font-weight: 600;
`;

export const CookieGhost = styled.button`
  border: 1px solid ${theme.colors.line};
  border-radius: 999px;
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
