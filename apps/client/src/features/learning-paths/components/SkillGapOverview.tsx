import type { GapConcept, Level, Overview } from '../schemas/overviewSchemas';
import {
  StyledAddressed,
  StyledConcept,
  StyledConceptHeader,
  StyledConceptList,
  StyledConceptName,
  StyledEmpty,
  StyledGap,
  StyledGapTitle,
  StyledGroup,
  StyledGroupTitle,
  StyledHowAddressed,
  StyledLabel,
  StyledMuted,
  StyledSkillList,
  StyledSummary,
  StyledSummaryItem,
  StyledValue,
} from './SkillGapOverview.styles';

export interface SkillGapOverviewProps {
  gap: Overview['gap'];
}

const GROUPS: ReadonlyArray<{ level: Level; title: string }> = [
  { level: 'basic', title: 'Foundational' },
  { level: 'intermediate', title: 'Intermediate' },
  { level: 'advanced', title: 'Advanced' },
];

const ConceptItem = ({
  concept,
  showAddressed,
}: {
  concept: GapConcept;
  showAddressed: boolean;
}) => (
  <StyledConcept>
    <StyledConceptHeader>
      <StyledConceptName>{concept.name}</StyledConceptName>
      {showAddressed && (
        <StyledAddressed $addressed={concept.addressed}>
          {concept.addressed ? 'Addressed by this path' : 'Not addressed'}
        </StyledAddressed>
      )}
    </StyledConceptHeader>
    {concept.description && <StyledMuted>{concept.description}</StyledMuted>}
  </StyledConcept>
);

export const SkillGapOverview = ({ gap }: SkillGapOverviewProps) => (
  <StyledGap aria-labelledby="skill-gap-title">
    <StyledGapTitle id="skill-gap-title">Skill gap</StyledGapTitle>

    <StyledSummary>
      <StyledSummaryItem>
        <StyledLabel>Your existing skills</StyledLabel>
        <StyledValue>
          {gap.existing_skills.length === 0 ? (
            <StyledMuted>No existing skills used</StyledMuted>
          ) : (
            <StyledSkillList>
              {gap.existing_skills.map((s) => (
                <li key={`${s.name}-${s.level}`}>
                  {s.name} ({s.level})
                </li>
              ))}
            </StyledSkillList>
          )}
        </StyledValue>
      </StyledSummaryItem>
      <StyledSummaryItem>
        <StyledLabel>Target skill</StyledLabel>
        <StyledValue>{gap.target_skill.name}</StyledValue>
        <StyledMuted>Current level: {gap.current_level || 'None'}</StyledMuted>
        <StyledMuted>Target level: {gap.target_level || 'None'}</StyledMuted>
      </StyledSummaryItem>
    </StyledSummary>

    {gap.empty ? (
      <StyledEmpty>No concepts were identified for this skill gap.</StyledEmpty>
    ) : (
      <>
        {GROUPS.map(({ level, title }) => {
          const concepts = gap.groups[level];
          if (concepts.length === 0) return null;
          return (
            <StyledGroup key={level} aria-label={title}>
              <StyledGroupTitle>{title}</StyledGroupTitle>
              <StyledConceptList>
                {concepts.map((c) => (
                  <ConceptItem key={c.id} concept={c} showAddressed />
                ))}
              </StyledConceptList>
            </StyledGroup>
          );
        })}
        {gap.how_addressed && <StyledHowAddressed>{gap.how_addressed}</StyledHowAddressed>}
      </>
    )}

    {gap.known.length > 0 && (
      <StyledGroup aria-label="Already known">
        <StyledGroupTitle>Already known</StyledGroupTitle>
        <StyledConceptList>
          {gap.known.map((c) => (
            <ConceptItem key={c.id} concept={c} showAddressed={false} />
          ))}
        </StyledConceptList>
      </StyledGroup>
    )}
  </StyledGap>
);
