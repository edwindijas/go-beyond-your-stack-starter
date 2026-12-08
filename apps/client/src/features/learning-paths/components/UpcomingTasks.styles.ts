import styled from 'styled-components';

export const StyledUpcoming = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledUpcomingTitle = styled.h2`
  margin: 0;
`;

export const StyledUpcomingList = styled.ol`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledUpcomingButton = styled.button`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  width: 100%;
  padding: ${({ theme }) => theme.spacing.md};
  color: inherit;
  text-align: left;
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  cursor: pointer;
`;

export const StyledUpcomingName = styled.span`
  font-weight: 600;
`;

export const StyledUpcomingMeta = styled.span`
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledUpcomingEmpty = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;
