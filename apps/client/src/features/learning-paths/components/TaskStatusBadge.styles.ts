import styled from 'styled-components';

export type BadgeStatus = 'current' | 'completed' | 'upcoming';

export const StyledBadge = styled.span<{ $status: BadgeStatus }>`
  display: inline-block;
  padding: ${({ theme }) => theme.spacing.xs} ${({ theme }) => theme.spacing.sm};
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  border-radius: 999px;
  border: 1px solid ${({ theme }) => theme.colors.border};
  color: ${({ theme, $status }) =>
    $status === 'current'
      ? theme.status.adapt.text
      : $status === 'completed'
        ? theme.status.ignore.text
        : theme.colors.mutedText};
  background: ${({ theme, $status }) =>
    $status === 'current'
      ? theme.status.adapt.background
      : $status === 'completed'
        ? theme.status.ignore.background
        : theme.colors.surface};
`;
