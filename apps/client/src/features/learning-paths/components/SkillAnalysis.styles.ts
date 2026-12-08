import styled from 'styled-components';
import type { AnalysisKind } from './AnalysisSection.styles';

export const StyledAnalysis = styled.section`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledAnalysisTitle = styled.h2`
  margin: 0;
  font-size: 1.25rem;
`;

export const StyledAnalysisSubtitle = styled.p`
  margin: 0;
  color: ${({ theme }) => theme.colors.mutedText};
`;

export const StyledSummary = styled.ul`
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: ${({ theme }) => theme.spacing.md};
  margin: 0;
  padding: 0;
  list-style: none;
`;

export const StyledSummaryCard = styled.li<{ $kind: AnalysisKind }>`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.xs};
  padding: ${({ theme }) => theme.spacing.md};
  color: ${({ theme, $kind }) => theme.analysis[$kind].text};
  background: ${({ theme, $kind }) => theme.analysis[$kind].background};
  border: 1px solid ${({ theme, $kind }) => theme.analysis[$kind].border};
  border-radius: 12px;
`;

export const StyledSummaryValue = styled.span`
  font-size: 1.75rem;
  font-weight: 700;
  line-height: 1.1;
`;

export const StyledSummaryLabel = styled.span`
  font-size: 0.875rem;
`;

export const StyledSections = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${({ theme }) => theme.spacing.md};
`;

export const StyledAllCovered = styled.p`
  margin: 0;
  padding: ${({ theme }) => theme.spacing.md};
  color: ${({ theme }) => theme.analysis.covered.text};
  background: ${({ theme }) => theme.analysis.covered.background};
  border: 1px solid ${({ theme }) => theme.analysis.covered.border};
  border-radius: 12px;
  font-weight: 600;
`;
