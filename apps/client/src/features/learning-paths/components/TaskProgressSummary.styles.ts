import styled from 'styled-components';

export const StyledSummary = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledSummaryTitle = styled.h1`
  margin: 0;
`;

export const StyledStats = styled.dl`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.lg};
  margin: 0;
`;

export const StyledStat = styled.div`
  display: flex;
  flex-direction: column;
`;

export const StyledStatLabel = styled.dt`
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledStatValue = styled.dd`
  margin: 0;
  font-size: 20px;
  font-weight: 700;
`;

export const StyledTrack = styled.div`
  height: 8px;
  overflow: hidden;
  background: ${({ theme }) => theme.colors.border};
  border-radius: 999px;
`;

export const StyledFill = styled.div<{ $percent: number }>`
  width: ${({ $percent }) => $percent}%;
  height: 100%;
  background: ${({ theme }) => theme.colors.inverse};
`;

export const StyledNotice = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.success};
  font-weight: 600;
`;

export const StyledMuted = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
