import styled from 'styled-components';
import { theme } from '../../analytics/styled-components/analytics.styles';

export const BodyGrid = styled.div`
  display: grid;
  gap: 1.25rem;
`;

export const ProviderRow = styled.div`
  display: grid;
  gap: 1rem;

  @media (min-width: 860px) {
    grid-template-columns: 1fr 1fr;
  }
`;

export const ProviderCard = styled.div`
  border: 1px solid ${theme.colors.line};
  background: ${theme.colors.bgElevated};
  padding: 1rem 1.1rem;
  display: grid;
  gap: 0.75rem;
`;

export const ProviderTitle = styled.h3`
  margin: 0;
  font-family: ${theme.fonts.display};
  font-size: 1.15rem;
  font-weight: 600;
`;

export const ProviderMeta = styled.p`
  margin: 0;
  color: ${theme.colors.muted};
  font-size: 0.92rem;
  line-height: 1.45;
`;

export const ActionRow = styled.div`
  display: flex;
  flex-wrap: wrap;
  gap: 0.55rem;
`;

export const PrimaryButton = styled.button`
  border: 0;
  background: ${theme.colors.accent};
  color: #04140d;
  padding: 0.55rem 0.9rem;
  font-weight: 600;
  cursor: pointer;

  &:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
`;

export const SecondaryButton = styled.button`
  border: 1px solid ${theme.colors.line};
  background: transparent;
  color: ${theme.colors.ink};
  padding: 0.55rem 0.9rem;
  cursor: pointer;

  &:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
`;

export const DangerButton = styled(SecondaryButton)`
  color: ${theme.colors.danger};
  border-color: rgba(255, 123, 114, 0.35);
`;

export const FormGrid = styled.form`
  display: grid;
  gap: 0.75rem;

  @media (min-width: 720px) {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    align-items: end;
  }
`;

export const Field = styled.label`
  display: grid;
  gap: 0.35rem;
  color: ${theme.colors.muted};
  font-size: 0.85rem;
`;

export const Input = styled.input`
  border: 1px solid ${theme.colors.line};
  background: #0c1712;
  color: ${theme.colors.ink};
  padding: 0.55rem 0.7rem;
`;

export const ChartWrap = styled.div`
  width: 100%;
  height: 260px;
`;

export const List = styled.ul`
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.45rem;
`;

export const ListItem = styled.li`
  display: flex;
  justify-content: space-between;
  gap: 0.75rem;
  align-items: center;
  border-bottom: 1px solid ${theme.colors.line};
  padding: 0.45rem 0;
  font-size: 0.92rem;
`;

export const CodeBlock = styled.pre`
  margin: 0;
  padding: 0.75rem;
  background: #0c1712;
  border: 1px solid ${theme.colors.line};
  color: ${theme.colors.ink};
  font-size: 0.78rem;
  white-space: pre-wrap;
  word-break: break-word;
`;

export const Badge = styled.span<{ $ok?: boolean }>`
  display: inline-block;
  font-size: 0.75rem;
  letter-spacing: 0.02em;
  color: ${({ $ok }) => ($ok ? theme.colors.accent : theme.colors.muted)};
`;
