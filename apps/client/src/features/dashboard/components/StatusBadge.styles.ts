import styled, { css } from 'styled-components';
import type { PathStatus } from '../schemas/dashboardSchemas';

export const StyledStatusBadge = styled.span<{ $status: PathStatus }>`
  display: inline-block;
  padding: 2px ${({ theme }) => theme.spacing.sm};
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  border-radius: 999px;
  border: 1px solid transparent;

  ${({ $status }) =>
    $status === 'completed'
      ? css`
          color: ${({ theme }) => theme.status.ignore.text};
          background: ${({ theme }) => theme.status.ignore.background};
        `
      : $status === 'in_progress'
        ? css`
            color: ${({ theme }) => theme.status.adapt.text};
            background: ${({ theme }) => theme.status.adapt.background};
          `
        : css`
            color: ${({ theme }) => theme.colors.mutedText};
            background: ${({ theme }) => theme.colors.background};
            border-color: ${({ theme }) => theme.colors.border};
          `}
`;
