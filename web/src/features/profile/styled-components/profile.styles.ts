import styled from 'styled-components';
import { theme } from '../../analytics/styled-components/analytics.styles';

export const ProfileFieldsGrid = styled.div`
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(12.5rem, 1fr));
  gap: 0.85rem 1rem;
`;

export const SettingsBlock = styled.div`
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  padding-top: 0.35rem;
  border-top: 1px solid ${theme.colors.line};
`;
