import type { GapAnalysis } from '../schemas/skillGapSchemas';
import {
  StyledCardGrid,
  StyledCardLabel,
  StyledCardValue,
  StyledSubheading,
  StyledSummary,
  StyledSummaryCard,
} from './SummaryCards.styles';

interface SummaryCardsProps {
  summary: GapAnalysis['summary'];
  levels: GapAnalysis['levels'];
}

const LEVELS = [
  ['basic', 'Basic'],
  ['intermediate', 'Intermediate'],
  ['advanced', 'Advanced'],
] as const;

/** Shows the counts exactly as the API returned them. */
export const SummaryCards = ({ summary, levels }: SummaryCardsProps) => (
  <StyledSummary aria-label="Gap summary">
    <StyledCardGrid>
      <StyledSummaryCard data-testid="summary-total">
        <StyledCardLabel>Total concepts</StyledCardLabel>
        <StyledCardValue>{summary.total}</StyledCardValue>
      </StyledSummaryCard>
      <StyledSummaryCard $tone="new" data-testid="summary-new">
        <StyledCardLabel>New</StyledCardLabel>
        <StyledCardValue>{summary.new}</StyledCardValue>
      </StyledSummaryCard>
      <StyledSummaryCard $tone="adapt" data-testid="summary-adapt">
        <StyledCardLabel>Adapt and fill gaps</StyledCardLabel>
        <StyledCardValue>{summary.adapt_and_fill_gaps}</StyledCardValue>
      </StyledSummaryCard>
      <StyledSummaryCard $tone="ignore" data-testid="summary-ignore">
        <StyledCardLabel>Applicable knowledge</StyledCardLabel>
        <StyledCardValue>{summary.ignore}</StyledCardValue>
      </StyledSummaryCard>
    </StyledCardGrid>
    <StyledSubheading>New concepts by level</StyledSubheading>
    <StyledCardGrid>
      {LEVELS.map(([level, label]) => (
        <StyledSummaryCard key={level} $tone="new" data-testid={`summary-level-${level}`}>
          <StyledCardLabel>{label}</StyledCardLabel>
          <StyledCardValue>{levels[level].new}</StyledCardValue>
        </StyledSummaryCard>
      ))}
    </StyledCardGrid>
  </StyledSummary>
);
