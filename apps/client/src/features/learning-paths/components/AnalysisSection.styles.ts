import styled from 'styled-components';

export type AnalysisKind = 'covered' | 'adapt' | 'new';

export const StyledSection = styled.section<{ $kind: AnalysisKind }>`
  border: 1px solid ${({ theme, $kind }) => theme.analysis[$kind].border};
  border-radius: 12px;
  background: ${({ theme }) => theme.colors.background};
  overflow: hidden;
`;

export const StyledSectionHeader = styled.h3`
  margin: 0;
`;

export const StyledToggle = styled.button<{ $kind: AnalysisKind }>`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${({ theme }) => theme.spacing.md};
  width: 100%;
  padding: ${({ theme }) => `${theme.spacing.md} ${theme.spacing.md}`};
  font: inherit;
  text-align: left;
  color: ${({ theme, $kind }) => theme.analysis[$kind].text};
  background: ${({ theme, $kind }) => theme.analysis[$kind].background};
  border: 0;
  cursor: pointer;
  &:focus-visible {
    outline: 2px solid ${({ theme }) => theme.colors.text};
    outline-offset: -2px;
  }
`;

export const StyledHeading = styled.span`
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
`;

export const StyledSectionTitle = styled.span`
  font-size: 1rem;
  font-weight: 700;
`;

export const StyledSectionHint = styled.span`
  color: ${({ theme }) => theme.colors.mutedText};
  font-size: 0.8125rem;
`;

export const StyledCount = styled.span`
  flex-shrink: 0;
  font-size: 1.25rem;
  font-weight: 700;
`;

export const StyledList = styled.ul`
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledEmpty = styled.p`
  margin: 0;
  padding: ${({ theme }) => theme.spacing.md};
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledMore = styled.button`
  display: block;
  width: 100%;
  padding: ${({ theme }) => theme.spacing.sm};
  font: inherit;
  font-weight: 600;
  color: ${({ theme }) => theme.colors.text};
  background: ${({ theme }) => theme.colors.surface};
  border: 0;
  border-top: 1px solid ${({ theme }) => theme.colors.border};
  cursor: pointer;
`;
