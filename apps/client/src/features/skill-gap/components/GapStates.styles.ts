import styled from 'styled-components';

export const StyledState = styled.div<{ $error?: boolean }>`
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => theme.spacing.xl};
  text-align: center;
  color: ${({ theme, $error }) => ($error ? theme.colors.danger : theme.colors.mutedText)};
  border: 1px dashed ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
`;

export const StyledStateTitle = styled.p`
  margin: 0;
  font-weight: 600;
`;

export const StyledRetryButton = styled.button`
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  font: inherit;
  cursor: pointer;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border: none;
  border-radius: ${({ theme }) => theme.spacing.xs};
`;
