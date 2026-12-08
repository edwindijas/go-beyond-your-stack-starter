import { Link } from 'react-router';
import styled, { css } from 'styled-components';

export const StyledActionLink = styled(Link)<{ $variant: 'primary' | 'secondary' }>`
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.lg};
  font-weight: 600;
  text-decoration: none;
  border-radius: ${({ theme }) => theme.spacing.xs};
  border: 1px solid ${({ theme }) => theme.colors.inverse};

  ${({ $variant }) =>
    $variant === 'primary'
      ? css`
          color: ${({ theme }) => theme.colors.background};
          background: ${({ theme }) => theme.colors.inverse};
        `
      : css`
          color: ${({ theme }) => theme.colors.text};
          background: ${({ theme }) => theme.colors.background};
        `}

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.inverse};
    outline-offset: 2px;
  }
`;
