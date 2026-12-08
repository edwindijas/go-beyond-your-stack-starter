import styled from 'styled-components';

export const StyledField = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
`;

export const StyledLabel = styled.label`
  font-size: 0.875rem;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledControl = styled.div<{ $invalid: boolean }>`
  display: flex;
  align-items: center;
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid
    ${({ theme, $invalid }) => ($invalid ? theme.colors.danger : theme.colors.border)};
  border-radius: ${({ theme }) => theme.spacing.sm};
  transition: border-color 120ms ease;

  &:hover {
    border-color: ${({ theme, $invalid }) =>
      $invalid ? theme.colors.danger : theme.colors.mutedText};
  }

  &:focus-within {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 1px;
  }

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;

export const StyledInput = styled.input`
  flex: 1;
  min-width: 0;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  font: inherit;
  color: ${({ theme }) => theme.colors.text};
  background: transparent;
  border: 0;
  outline: none;

  &:disabled {
    color: ${({ theme }) => theme.colors.mutedText};
    cursor: not-allowed;
  }
`;

export const StyledAdornment = styled.div`
  display: flex;
  padding-right: ${({ theme }) => theme.spacing.xs};
`;

export const StyledHint = styled.p`
  margin: 0;
  font-size: 0.8125rem;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledError = styled.p`
  margin: 0;
  font-size: 0.8125rem;
  color: ${({ theme }) => theme.colors.danger};
`;
