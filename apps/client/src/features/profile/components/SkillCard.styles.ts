import styled from 'styled-components';

export const StyledSkillCard = styled.li`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  background: ${({ theme }) => theme.colors.background};
  border: 1px solid ${({ theme }) => theme.colors.border};
  border-radius: ${({ theme }) => theme.spacing.sm};
  transition: border-color 120ms ease;

  &:hover,
  &:focus-within {
    border-color: ${({ theme }) => theme.colors.mutedText};
  }

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;

export const StyledSkillText = styled.div`
  display: flex;
  flex-direction: column;
  min-width: 0;
`;

export const StyledSkillName = styled.span`
  overflow: hidden;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
  text-overflow: ellipsis;
  white-space: nowrap;
`;

export const StyledSkillMeta = styled.span`
  font-size: 0.8125rem;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledEditButton = styled.button`
  display: inline-flex;
  flex: none;
  padding: ${({ theme }) => theme.spacing.xs};
  color: ${({ theme }) => theme.colors.mutedText};
  background: transparent;
  border: 0;
  border-radius: ${({ theme }) => theme.spacing.xs};
  cursor: pointer;

  &:hover {
    color: ${({ theme }) => theme.colors.text};
    background: ${({ theme }) => theme.colors.surface};
  }

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }
`;
