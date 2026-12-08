import styled from 'styled-components';

export const StyledSummary = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledCardGrid = styled.ul`
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledSummaryCard = styled.li<{ $tone?: 'new' | 'adapt' | 'ignore' }>`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: ${({ theme }) => theme.spacing.md};
  border: 1px solid
    ${({ theme, $tone }) => ($tone ? theme.status[$tone].text : theme.colors.border)};
  border-radius: ${({ theme }) => theme.spacing.sm};
  background: ${({ theme, $tone }) =>
    $tone ? theme.status[$tone].background : theme.colors.surface};
`;

export const StyledCardLabel = styled.span`
  font-size: 13px;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledCardValue = styled.span`
  font-size: 28px;
  font-weight: 700;
  color: ${({ theme }) => theme.colors.text};
`;

export const StyledSubheading = styled.h3`
  margin: 0;
  font-size: 14px;
  color: ${({ theme }) => theme.colors.mutedText};
`;
