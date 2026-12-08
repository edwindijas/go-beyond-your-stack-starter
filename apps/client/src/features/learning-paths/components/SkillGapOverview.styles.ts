import styled from 'styled-components';

export const StyledGap = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.lg};
`;

export const StyledGapTitle = styled.h2`
  margin: 0;
  font-size: 20px;
`;

export const StyledSummary = styled.dl`
  display: grid;
  grid-template-columns: 1fr;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;

  @media (min-width: 640px) {
    grid-template-columns: repeat(2, 1fr);
  }
`;

export const StyledSummaryItem = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: ${({ theme }) => theme.spacing.md};
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 8px;
`;

export const StyledLabel = styled.dt`
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 14px;
`;

export const StyledValue = styled.dd`
  margin: 0;
  font-weight: 600;
`;

export const StyledSkillList = styled.ul`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledMuted = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledGroup = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledGroupTitle = styled.h3`
  margin: 0;
  font-size: 16px;
`;

export const StyledConceptList = styled.ul`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledConcept = styled.li`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 8px;
`;

export const StyledConceptHeader = styled.div`
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledConceptName = styled.span`
  font-weight: 600;
`;

export const StyledAddressed = styled.span<{ $addressed: boolean }>`
  padding: 2px ${({ theme }) => theme.spacing.sm};
  color: ${({ theme, $addressed }) =>
    $addressed ? theme.status.ignore.text : theme.status.adapt.text};
  font-size: 12px;
  background: ${({ theme, $addressed }) =>
    $addressed ? theme.status.ignore.background : theme.status.adapt.background};
  border-radius: 999px;
`;

export const StyledHowAddressed = styled.p`
  margin: 0;
  padding: ${({ theme }) => theme.spacing.md};
  background: ${({ theme }) => theme.colors.surface};
  border-radius: 8px;
`;

export const StyledEmpty = styled.p`
  margin: 0;
  padding: ${({ theme }) => theme.spacing.lg};
  color: ${({ theme }) => theme.colors.mutedText};
  text-align: center;
  background: ${({ theme }) => theme.colors.surface};
  border-radius: 8px;
`;
