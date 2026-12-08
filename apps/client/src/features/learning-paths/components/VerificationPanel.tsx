import type { VerificationResult } from '../schemas/taskSchemas';
import {
  StyledFeedback,
  StyledHeading,
  StyledItem,
  StyledList,
  StyledListTitle,
  StyledMeta,
  StyledPanel,
  StyledSection,
} from './VerificationPanel.styles';

export interface VerificationPanelProps {
  result?: VerificationResult | null;
  /** True when a submission exists that has not been reviewed. */
  hasPendingSubmission?: boolean;
}

const STATUS_LABELS: Record<VerificationResult['status'], string> = {
  pending: 'Pending',
  verified: 'Verified',
  rejected: 'Rejected',
};

const LISTS = [
  ['strengths', 'Strengths'],
  ['improvements', 'Improvements'],
  ['suggestions', 'Suggestions'],
  ['recommendations', 'Recommendations'],
] as const;

/** Shows the verification result as plain text. React escapes all text, so no HTML is rendered. */
export const VerificationPanel = ({
  result,
  hasPendingSubmission = false,
}: VerificationPanelProps) => {
  if (!result) {
    if (!hasPendingSubmission) {
      return null;
    }
    return (
      <StyledPanel aria-label="Verification">
        <StyledHeading>Verification</StyledHeading>
        <StyledMeta>Not reviewed yet</StyledMeta>
      </StyledPanel>
    );
  }
  return (
    <StyledPanel aria-label="Verification">
      <StyledHeading>Verification</StyledHeading>
      <StyledMeta>Status: {STATUS_LABELS[result.status]}</StyledMeta>
      <StyledMeta>Outcome achieved: {result.outcome_achieved ? 'Yes' : 'No'}</StyledMeta>
      <StyledFeedback>{result.feedback}</StyledFeedback>
      {LISTS.map(([key, title]) =>
        result[key].length === 0 ? null : (
          <StyledSection key={key} data-testid={`verification-${key}`}>
            <StyledListTitle>{title}</StyledListTitle>
            <StyledList>
              {result[key].map((text, index) => (
                <StyledItem key={index}>{text}</StyledItem>
              ))}
            </StyledList>
          </StyledSection>
        ),
      )}
    </StyledPanel>
  );
};
