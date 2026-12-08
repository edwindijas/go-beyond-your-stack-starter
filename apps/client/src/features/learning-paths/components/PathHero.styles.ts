import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledHero = styled.header`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.lg};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 12px;
  box-shadow: 0 1px 2px ${({ theme }) => theme.colors.border};
`;

export const StyledTopRow = styled.div`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
  flex-wrap: wrap;
`;

export const StyledBackLink = styled(Link)`
  color: ${({ theme }) => theme.colors.text};
  font-weight: 600;
`;

export const StyledTitleRow = styled.div`
  display: flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledIcon = styled.span`
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border-radius: 12px;
  font-size: 1.125rem;
  font-weight: 700;
`;

export const StyledTitle = styled.h1`
  margin: 0;
  overflow-wrap: anywhere;
`;

export const StyledChips = styled.ul`
  display: flex;
  flex-wrap: wrap;
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledChip = styled.li`
  padding: ${({ theme }) => `${theme.spacing.xs} ${theme.spacing.sm}`};
  color: ${({ theme }) => theme.colors.mutedText};
  background: ${({ theme }) => theme.colors.surface};
  border-radius: 999px;
  font-size: 0.8125rem;
`;

export const StyledDescription = styled.p`
  margin: 0;
  line-height: 1.6;
`;

export const StyledAssistantButton = styled.button`
  padding: ${({ theme }) => `${theme.spacing.xs} ${theme.spacing.md}`};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: 999px;
  cursor: pointer;
  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }
`;
