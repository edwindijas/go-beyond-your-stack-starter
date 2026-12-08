import { useId, useState } from 'react';

import { getParentName } from '../utils/groupByLevel';
import type { GapConcept } from '../schemas/skillGapSchemas';
import { ConceptItem } from './ConceptItem';
import {
  StyledLevelCounts,
  StyledLevelHeading,
  StyledLevelList,
  StyledLevelRegion,
  StyledLevelSection,
  StyledLevelToggle,
} from './LevelSection.styles';

export interface LevelCounts {
  total: number;
  new: number;
  adapt_and_fill_gaps: number;
  ignore: number;
}

interface LevelSectionProps {
  /** Section title, for example "Basic". */
  title: string;
  counts: LevelCounts;
  concepts: readonly GapConcept[];
  /** Concept id to name map, used to show parent names. */
  parentNames: ReadonlyMap<number, string>;
  initialExpanded?: boolean;
}

export const LevelSection = ({
  title,
  counts,
  concepts,
  parentNames,
  initialExpanded = false,
}: LevelSectionProps) => {
  const [expanded, setExpanded] = useState(initialExpanded);
  const regionId = useId();

  return (
    <StyledLevelSection>
      <StyledLevelHeading>
        <StyledLevelToggle
          type="button"
          aria-expanded={expanded}
          aria-controls={regionId}
          onClick={() => setExpanded((value) => !value)}
        >
          <span>{title}</span>
          <StyledLevelCounts>
            <span>Total: {counts.total}</span>
            <span>New: {counts.new}</span>
            <span>Adapt and fill gaps: {counts.adapt_and_fill_gaps}</span>
            <span>Ignore: {counts.ignore}</span>
          </StyledLevelCounts>
        </StyledLevelToggle>
      </StyledLevelHeading>
      <StyledLevelRegion
        id={regionId}
        role="region"
        aria-label={`${title} concepts`}
        hidden={!expanded}
      >
        {expanded && (
          <StyledLevelList>
            {concepts.map((concept) => (
              <ConceptItem
                key={concept.id}
                concept={concept}
                parentName={getParentName(concept, parentNames)}
              />
            ))}
          </StyledLevelList>
        )}
      </StyledLevelRegion>
    </StyledLevelSection>
  );
};
