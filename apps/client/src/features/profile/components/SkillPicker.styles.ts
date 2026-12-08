import styled from 'styled-components';

export const StyledPicker = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledResults = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
  max-height: min(48vh, 420px);
  overflow-y: auto;
  padding-right: ${({ theme }) => theme.spacing.xs};
`;

export const StyledSection = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledSectionTitle = styled.h3`
  margin: 0;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledGrid = styled.ul`
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: ${({ theme }) => theme.spacing.sm};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledOption = styled.button<{ $selected: boolean }>`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.sm};
  width: 100%;
  padding: ${({ theme }) => `${theme.spacing.sm} ${theme.spacing.md}`};
  font: inherit;
  text-align: left;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme, $selected }) => ($selected ? theme.colors.surface : theme.colors.background)};
  border: 1px solid
    ${({ theme, $selected }) => ($selected ? theme.colors.inverse : theme.colors.border)};
  border-radius: ${({ theme }) => theme.spacing.sm};
  cursor: pointer;
  transition:
    background-color 120ms ease,
    border-color 120ms ease;

  &:hover {
    border-color: ${({ theme }) => theme.colors.inverse};
  }

  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: 2px;
  }

  @media (prefers-reduced-motion: reduce) {
    transition: none;
  }
`;

export const StyledOptionText = styled.span`
  display: flex;
  flex-direction: column;
  min-width: 0;
`;

export const StyledOptionName = styled.span`
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
`;

export const StyledOptionType = styled.span`
  font-size: 0.75rem;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledCheck = styled.span`
  display: inline-flex;
  flex: none;
`;

export const StyledMessage = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledError = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.danger};
`;

export const StyledRetry = styled.div`
  display: flex;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledFooter = styled.div`
  display: flex;
  flex: 1;
  flex-wrap: wrap;
  align-items: center;
  gap: ${({ theme }) => theme.spacing.sm};
`;

export const StyledSummary = styled.div`
  display: flex;
  flex: 1 1 200px;
  flex-direction: column;
  min-width: 0;
`;

export const StyledSummaryCount = styled.span`
  font-weight: 600;
`;

export const StyledSummaryNames = styled.span`
  overflow: hidden;
  font-size: 0.8125rem;
  color: ${({ theme }) => theme.colors.mutedText};
  text-overflow: ellipsis;
  white-space: nowrap;
`;

export const StyledActions = styled.div`
  display: flex;
  gap: ${({ theme }) => theme.spacing.sm};
`;
