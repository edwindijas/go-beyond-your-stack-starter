import styled from 'styled-components';

export const StyledNav = styled.nav`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledNavButton = styled.button`
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  background: transparent;
  border: 1px solid ${({ theme }) => theme.colors.inverse};
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;

  &:disabled {
    color: ${({ theme }) => theme.colors.mutedText};
    border-color: ${({ theme }) => theme.colors.border};
    cursor: not-allowed;
  }
`;

export const StyledNavCurrent = styled.span`
  font-weight: 700;
`;
