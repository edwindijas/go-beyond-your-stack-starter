import styled from 'styled-components';

export const StyledCompleted = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledCompletedTitle = styled.h2`
  margin: 0;
`;

export const StyledCompletedList = styled.ul`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledCompletedRow = styled.li`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledCompletedInfo = styled.div`
  display: flex;
  flex-direction: column;
`;

export const StyledCompletedStatus = styled.span`
  color: ${({ theme }) => theme.colors.success};
`;

export const StyledCompletedDate = styled.span`
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledReviewButton = styled.button`
  padding: ${({ theme }) => `${theme.spacing.xs} ${theme.spacing.md}`};
  background: transparent;
  border: 1px solid ${({ theme }) => theme.colors.inverse};
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
`;

export const StyledCompletedEmpty = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
