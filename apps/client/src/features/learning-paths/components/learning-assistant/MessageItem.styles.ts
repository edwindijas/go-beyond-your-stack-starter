import styled from 'styled-components';

export const StyledMessage = styled.li<{ $role: 'user' | 'assistant' }>`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  align-self: ${({ $role }) => ($role === 'user' ? 'flex-end' : 'flex-start')};
  max-width: 92%;
  min-width: 0;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  color: ${({ theme, $role }) => ($role === 'user' ? theme.colors.background : theme.colors.text)};
  background: ${({ theme, $role }) =>
    $role === 'user' ? theme.colors.inverse : theme.colors.surface};
  border-radius: ${({ theme }) => theme.spacing.sm};
  list-style: none;
  overflow-wrap: anywhere;
`;

export const StyledAuthor = styled.span`
  font-size: 0.75rem;
  font-weight: 600;
  opacity: 0.7;
`;

export const StyledParagraph = styled.p`
  margin: 0;
  white-space: pre-wrap;
`;

export const StyledCodeBlock = styled.pre`
  margin: 0;
  padding: ${({ theme }) => theme.spacing.sm};
  overflow-x: auto;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.xs};
  font-size: 0.8125rem;

  code {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }
`;
