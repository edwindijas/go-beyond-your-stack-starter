import styled from 'styled-components';

export const StyledStatsGrid = styled.ul`
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledStat = styled.li`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: ${({ theme }) => theme.spacing.md};
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledStatValue = styled.span`
  font-size: 28px;
  font-weight: 700;
`;

export const StyledStatLabel = styled.span`
  font-size: 14px;
  color: ${({ theme }) => theme.colors.mutedText};
`;
