import styled from 'styled-components';

/** The scrolling area. It scrolls on its own, so the input below stays in view. */
export const StyledMessageList = styled.ol`
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  min-height: 0;
  margin: 0;
  padding: ${({ theme }) => theme.spacing.md};
  overflow-y: auto;
  list-style: none;
`;

export const StyledErrorBox = styled.li`
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.md};
  color: ${({ theme }) => theme.colors.danger};
  border: 1px solid ${({ theme }) => theme.colors.danger};
  border-radius: ${({ theme }) => theme.spacing.sm};
  list-style: none;
`;

export const StyledErrorText = styled.p`
  margin: 0;
`;

export const StyledRetryButton = styled.button`
  padding: ${({ theme }) => `${theme.spacing.xs} ${theme.spacing.md}`};
  font: inherit;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;
`;

export const StyledTypingItem = styled.li`
  display: flex;
  list-style: none;
`;
