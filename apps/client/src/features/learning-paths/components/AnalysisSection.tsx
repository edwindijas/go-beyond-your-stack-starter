import { useId, useState } from 'react';
import type { AnalysisItem } from '../schemas/overviewSchemas';
import { AnalysisItemRow } from './AnalysisItemRow';
import {
  StyledCount,
  StyledEmpty,
  StyledHeading,
  StyledList,
  StyledMore,
  StyledSection,
  StyledSectionHeader,
  StyledSectionHint,
  StyledSectionTitle,
  StyledToggle,
  type AnalysisKind,
} from './AnalysisSection.styles';

export const PAGE_SIZE = 10;
/** A category with at most this many concepts starts open. Longer ones start closed. */
export const OPEN_BY_DEFAULT_LIMIT = 5;

export interface AnalysisSectionProps {
  kind: AnalysisKind;
  title: string;
  hint: string;
  emptyText: string;
  items: readonly AnalysisItem[];
  started: boolean;
}

/** One classification of the analysis. It opens and closes, and lists its concepts ten at a time. */
export const AnalysisSection = ({
  kind,
  title,
  hint,
  emptyText,
  items,
  started,
}: AnalysisSectionProps) => {
  const [open, setOpen] = useState(items.length > 0 && items.length <= OPEN_BY_DEFAULT_LIMIT);
  const [shown, setShown] = useState(PAGE_SIZE);
  const bodyId = useId();
  return (
    <StyledSection $kind={kind}>
      <StyledSectionHeader>
        <StyledToggle
          type="button"
          $kind={kind}
          aria-expanded={open}
          aria-controls={bodyId}
          onClick={() => setOpen((v) => !v)}
        >
          <StyledHeading>
            <StyledSectionTitle>{title}</StyledSectionTitle>
            <StyledSectionHint>{hint}</StyledSectionHint>
          </StyledHeading>
          <StyledCount aria-label={`${items.length} concepts`}>{items.length}</StyledCount>
        </StyledToggle>
      </StyledSectionHeader>
      {open && (
        <div id={bodyId}>
          {items.length === 0 ? (
            <StyledEmpty>{emptyText}</StyledEmpty>
          ) : (
            <>
              <StyledList>
                {items.slice(0, shown).map((item) => (
                  <AnalysisItemRow key={item.id} item={item} started={started} />
                ))}
              </StyledList>
              {items.length > shown && (
                <StyledMore type="button" onClick={() => setShown((n) => n + PAGE_SIZE)}>
                  Show more ({items.length - shown} left)
                </StyledMore>
              )}
            </>
          )}
        </div>
      )}
    </StyledSection>
  );
};
