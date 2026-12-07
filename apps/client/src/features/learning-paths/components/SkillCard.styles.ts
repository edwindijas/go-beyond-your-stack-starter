import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledSkillCard = styled(Link)`
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: ${({ theme }) => theme.spacing.md};
  min-height: 220px;
  padding: ${({ theme }) => theme.spacing.lg};
  color: ${({ theme }) => theme.colors.text};
  text-decoration: none;
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};

  &:hover,
  &:focus-visible {
    border-color: ${({ theme }) => theme.colors.inverse};
  }
`;

export const StyledSkillName = styled.h3`
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  overflow-wrap: anywhere;
`;

export const StyledStatus = styled.span`
  font-size: 13px;
  color: ${({ theme }) => theme.colors.success};
  font-weight: 600;
`;

export const StyledType = styled.span`
  font-size: 13px;
  color: ${({ theme }) => theme.colors.mutedText};
  text-transform: capitalize;
`;

export const StyledAction = styled.span`
  margin-top: auto;
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  font-weight: 600;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border-radius: ${({ theme }) => theme.spacing.xs};
`;
