import styled from 'styled-components';

export const StyledProgress = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledProgressHeader = styled.div`
  display: flex;
  align-items: baseline;
  justify-content: space-between;
`;

export const StyledPercent = styled.span`
  font-size: 24px;
  font-weight: 700;
`;

export const StyledTrack = styled.div`
  height: 12px;
  overflow: hidden;
  background: ${({ theme }) => theme.colors.border};
  border-radius: 999px;
`;

export const StyledFill = styled.div<{ $percent: number }>`
  width: ${({ $percent }) => $percent}%;
  height: 100%;
  background: ${({ theme }) => theme.colors.inverse};
  border-radius: 999px;
  transition: width 0.6s ease;

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;

export const StyledCounts = styled.p`
  display: flex;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
