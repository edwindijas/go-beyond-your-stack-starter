import styled from 'styled-components';

export const StyledStatusMessage = styled.p<{ $variant: 'success' | 'error' }>`
  margin: 0;
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  color: ${({ theme, $variant }) =>
    $variant === 'error' ? theme.colors.danger : theme.colors.success};
  border: 1px solid
    ${({ theme, $variant }) => ($variant === 'error' ? theme.colors.danger : theme.colors.success)};
  border-radius: ${({ theme }) => theme.spacing.xs};
`;
