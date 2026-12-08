import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledTaskNavigator = styled.nav`
  display: flex;
  flex-wrap: wrap;
  align-items: stretch;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledNeighbour = styled.div<{ $align: 'start' | 'end' }>`
  display: flex;
  flex: 1 1 160px;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  min-width: 0;
  text-align: ${({ $align }) => ($align === 'end' ? 'right' : 'left')};
`;

export const StyledDirection = styled.span`
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.875rem;
`;

export const StyledNeighbourLink = styled(Link)`
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
  overflow-wrap: anywhere;
`;

export const StyledLocked = styled.span`
  color: ${({ theme }) => theme.colors.mutedText};
  font-weight: 600;
`;

export const StyledPosition = styled.p`
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  margin: 0;
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  border: 2px solid ${({ theme }) => theme.colors.text};
  border-radius: 999px;
  background: ${({ theme }) => theme.colors.surface};
  font-weight: 700;
`;
