import styled from 'styled-components';

export const StyledItem = styled.li`
  border-top: 1px solid ${({ theme }) => theme.colors.border};
  &:first-child {
    border-top: 0;
  }
`;

export const StyledItemButton = styled.button`
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
  width: 100%;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  font: inherit;
  text-align: left;
  color: ${({ theme }) => theme.colors.text};
  background: transparent;
  border: 0;
  cursor: pointer;
  &:hover {
    background: ${({ theme }) => theme.colors.surface};
  }
  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: -2px;
  }
`;

export const StyledItemName = styled.span`
  font-weight: 600;
  min-width: 0;
  overflow-wrap: anywhere;
`;

export const StyledItemMeta = styled.span`
  flex-shrink: 0;
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.8125rem;
  text-align: right;
`;

export const StyledDetails = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
  padding: ${({ theme }) => `0 ${theme.spacing.md} ${theme.spacing.md}`};
  color: ${({ theme }) => theme.colors.text};
  font-size: 0.9375rem;
`;

export const StyledParagraph = styled.p`
  margin: 0;
`;

export const StyledFacts = styled.dl`
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  margin: 0;
`;

export const StyledFactLabel = styled.dt`
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.75rem;
`;

export const StyledFactValue = styled.dd`
  margin: 0;
  font-weight: 600;
`;
