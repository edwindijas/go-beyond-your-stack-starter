import styled from 'styled-components';

export const StyledStreak = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledStreakTitle = styled.h2`
  margin: 0;
  font-size: 20px;
`;

export const StyledStreakNumbers = styled.div`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.lg};
`;

export const StyledStreakFigure = styled.div`
  display: flex;
  flex-direction: column;
`;

export const StyledStreakValue = styled.span`
  font-size: 32px;
  font-weight: 700;
`;

export const StyledStreakLabel = styled.span`
  font-size: 14px;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledStreakMessage = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
