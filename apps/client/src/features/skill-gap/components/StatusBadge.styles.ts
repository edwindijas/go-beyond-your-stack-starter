import styled from 'styled-components';

export type StatusTone = 'new' | 'adapt' | 'ignore';

export const StyledStatusBadge = styled.span<{ $tone: StatusTone }>`
  display: inline-flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: 2px ${({ theme }) => theme.spacing.sm};
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  color: ${({ theme, $tone }) => theme.status[$tone].text};
  background: ${({ theme, $tone }) => theme.status[$tone].background};
  border: 1px solid ${({ theme, $tone }) => theme.status[$tone].text};
  border-radius: ${({ theme }) => theme.spacing.xs};
`;

export const StyledStatusGlyph = styled.span`
  font-size: 13px;
  line-height: 1;
`;
