import styled from 'styled-components';

export const StyledTimeline = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledTimelineTitle = styled.h2`
  margin: 0;
`;

export const StyledGroupList = styled.ul`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledGroup = styled.li`
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledGroupHeader = styled.div`
  display: flex;
  justify-content: space-between;
  font-weight: 600;
`;

export const StyledGroupMark = styled.span<{ $done: boolean }>`
  color: ${({ theme, $done }) => ($done ? theme.colors.success : theme.colors.mutedText)};
`;

export const StyledConceptList = styled.ul`
  margin: ${({ theme }) => theme.spacing.sm} 0 0;
  padding: 0;
  list-style: none;
`;

export const StyledConcept = styled.li<{ $done: boolean }>`
  color: ${({ theme, $done }) => ($done ? theme.colors.text : theme.colors.mutedText)};
`;

export const StyledTimelineEmpty = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
