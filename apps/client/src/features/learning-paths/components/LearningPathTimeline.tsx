import type { TaskOverview } from '../schemas/overviewSchemas';
import {
  StyledConcept,
  StyledConceptList,
  StyledGroup,
  StyledGroupHeader,
  StyledGroupList,
  StyledGroupMark,
  StyledTimeline,
  StyledTimelineEmpty,
  StyledTimelineTitle,
} from './LearningPathTimeline.styles';

export interface LearningPathTimelineProps {
  structure: TaskOverview['structure'];
}

export const LearningPathTimeline = ({ structure }: LearningPathTimelineProps) => (
  <StyledTimeline aria-label="Path structure">
    <StyledTimelineTitle>Path structure</StyledTimelineTitle>
    {structure.length === 0 ? (
      <StyledTimelineEmpty>No concepts in this path.</StyledTimelineEmpty>
    ) : (
      <StyledGroupList>
        {structure.map((group) => {
          const done = group.total > 0 && group.completed === group.total;
          return (
            <StyledGroup key={`${group.category}:${group.level}`}>
              <StyledGroupHeader>
                <span>
                  {group.category} ({group.level})
                </span>
                <StyledGroupMark $done={done}>
                  {done ? '✓ ' : ''}
                  {group.completed}/{group.total}
                </StyledGroupMark>
              </StyledGroupHeader>
              <StyledConceptList>
                {group.concepts.map((concept) => (
                  <StyledConcept key={concept.id} $done={concept.completed}>
                    <span aria-hidden="true">{concept.completed ? '✓' : '○'}</span> {concept.name}
                    {concept.completed ? ' (completed)' : ''}
                  </StyledConcept>
                ))}
              </StyledConceptList>
            </StyledGroup>
          );
        })}
      </StyledGroupList>
    )}
  </StyledTimeline>
);
