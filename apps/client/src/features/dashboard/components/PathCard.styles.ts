import { Link } from 'react-router';
import styled from 'styled-components';

export const StyledPathCard = styled.article`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  padding: ${({ theme }) => theme.spacing.lg};
  background: ${({ theme }) => theme.colors.surface};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  cursor: pointer;

  &:hover,
  &:focus-within {
    border-color: ${({ theme }) => theme.colors.inverse};
  }
`;

export const StyledPathHeader = styled.div`
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledPathTitle = styled.h3`
  margin: 0;
  font-size: 18px;
  overflow-wrap: anywhere;
`;

export const StyledPathLink = styled(Link)`
  color: ${({ theme }) => theme.colors.text};
  text-decoration: none;

  &:hover {
    text-decoration: underline;
  }

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.inverse};
    outline-offset: 2px;
  }
`;

export const StyledSkillType = styled.span`
  font-size: 13px;
  color: ${({ theme }) => theme.colors.mutedText};
  text-transform: capitalize;
`;

export const StyledPathDescription = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledProgressRow = styled.div`
  display: flex;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.sm};
  font-size: 14px;
`;

export const StyledPathMeta = styled.p`
  margin: 0;
  font-size: 13px;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledPathAction = styled.button`
  align-self: flex-start;
  margin-top: auto;
  padding: ${({ theme }) => theme.spacing.sm} ${({ theme }) => theme.spacing.md};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.background};
  background: ${({ theme }) => theme.colors.inverse};
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.inverse};
    outline-offset: 2px;
  }
`;
