import styled from 'styled-components';

export const StyledToggle = styled.button`
  display: inline-flex;
  padding: ${({ theme }) => theme.spacing.xs};
  color: ${({ theme }) => theme.colors.mutedText};
  background: transparent;
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;

  &:hover {
    color: ${({ theme }) => theme.colors.text};
  }

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 1px;
  }
`;
