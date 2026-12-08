import styled from 'styled-components';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';

export const StyledButton = styled.button<{ $variant: ButtonVariant }>`
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  font: inherit;
  font-weight: 600;
  line-height: 1.25;
  white-space: nowrap;
  color: ${({ theme, $variant }) => {
    switch ($variant) {
      case 'primary':
        return theme.colors.background;
      case 'danger':
        return theme.colors.danger;
      default:
        return theme.colors.text;
    }
  }};
  background: ${({ theme, $variant }) =>
    $variant === 'primary'
      ? theme.colors.inverse
      : $variant === 'ghost'
        ? 'transparent'
        : theme.colors.background};
  border: 1px solid
    ${({ theme, $variant }) => {
      switch ($variant) {
        case 'primary':
          return theme.colors.inverse;
        case 'danger':
          return theme.colors.danger;
        case 'ghost':
          return 'transparent';
        default:
          return theme.colors.border;
      }
    }};
  border-radius: ${({ theme }) => theme.spacing.sm};
  cursor: pointer;
  transition:
    background-color 120ms ease,
    border-color 120ms ease,
    opacity 120ms ease;

  &:hover:not(:disabled) {
    background: ${({ theme, $variant }) =>
      $variant === 'primary' ? theme.colors.text : theme.colors.surface};
  }

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;
