import styled from 'styled-components';

export const StyledStats = styled.dl`
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
`;

export const StyledStat = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: ${({ theme }) => theme.spacing.md};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 12px;
`;

export const StyledStatLabel = styled.dt`
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.8125rem;
`;

export const StyledStatValue = styled.dd`
  margin: 0;
  font-size: 1.5rem;
  font-weight: 700;
`;

export const StyledStatNote = styled.dd`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.75rem;
`;

export const StyledNote = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.875rem;
`;
