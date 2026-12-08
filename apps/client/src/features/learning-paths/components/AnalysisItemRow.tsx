import { useId, useState } from 'react';
import type { AnalysisItem } from '../schemas/overviewSchemas';
import { formatMinutes } from '../utils/formatMinutes';
import {
  StyledDetails,
  StyledFactLabel,
  StyledFacts,
  StyledFactValue,
  StyledItem,
  StyledItemButton,
  StyledItemMeta,
  StyledItemName,
  StyledParagraph,
} from './AnalysisItemRow.styles';

export interface AnalysisItemRowProps {
  item: AnalysisItem;
  /** True when the learner's path exists, so task counts and durations are real. */
  started: boolean;
}

const capitalise = (s: string): string => (s === '' ? s : s[0]!.toUpperCase() + s.slice(1));

const summary = (item: AnalysisItem): string => {
  if (item.existing_skill && item.current_level) {
    return `${item.existing_skill} · ${capitalise(item.current_level)}`;
  }
  return `Requires ${item.required_level}`;
};

/** One concept of the analysis. It is collapsed until the learner opens it. */
export const AnalysisItemRow = ({ item, started }: AnalysisItemRowProps) => {
  const [open, setOpen] = useState(false);
  const detailsId = useId();
  const hasTasks = started && item.classification !== 'no_need' && item.tasks > 0;
  return (
    <StyledItem>
      <StyledItemButton
        type="button"
        aria-expanded={open}
        aria-controls={detailsId}
        onClick={() => setOpen((v) => !v)}
      >
        <StyledItemName>{item.name}</StyledItemName>
        <StyledItemMeta>{summary(item)}</StyledItemMeta>
      </StyledItemButton>
      {open && (
        <StyledDetails id={detailsId}>
          {item.description && <StyledParagraph>{item.description}</StyledParagraph>}
          <StyledParagraph>{item.explanation}</StyledParagraph>
          <StyledFacts>
            {item.existing_skill && (
              <div>
                <StyledFactLabel>Existing skill</StyledFactLabel>
                <StyledFactValue>{item.existing_skill}</StyledFactValue>
              </div>
            )}
            {item.current_level && (
              <div>
                <StyledFactLabel>Current proficiency</StyledFactLabel>
                <StyledFactValue>{capitalise(item.current_level)}</StyledFactValue>
              </div>
            )}
            <div>
              <StyledFactLabel>Required proficiency</StyledFactLabel>
              <StyledFactValue>{capitalise(item.required_level)}</StyledFactValue>
            </div>
            {item.similarity !== null && item.classification === 'adapt' && (
              <div>
                <StyledFactLabel>Similarity</StyledFactLabel>
                <StyledFactValue>{Math.round(item.similarity * 100)}%</StyledFactValue>
              </div>
            )}
            {hasTasks && (
              <>
                <div>
                  <StyledFactLabel>Learning tasks</StyledFactLabel>
                  <StyledFactValue>{item.tasks}</StyledFactValue>
                </div>
                <div>
                  <StyledFactLabel>
                    {item.classification === 'adapt' ? 'Adjusted duration' : 'Estimated duration'}
                  </StyledFactLabel>
                  <StyledFactValue>
                    {formatMinutes(item.adjusted_minutes)}
                    {item.classification === 'adapt' &&
                      ` (was ${formatMinutes(item.original_minutes)})`}
                  </StyledFactValue>
                </div>
              </>
            )}
          </StyledFacts>
        </StyledDetails>
      )}
    </StyledItem>
  );
};
