import type { GapConcept } from '../schemas/skillGapSchemas';
import {
  StyledConceptHeader,
  StyledConceptItem,
  StyledConceptMeta,
  StyledConceptName,
  StyledConceptText,
} from './ConceptItem.styles';
import { StatusBadge } from './StatusBadge';

interface ConceptItemProps {
  concept: GapConcept;
  /** Name of the parent concept, when the concept has one. */
  parentName?: string;
}

export const ConceptItem = ({ concept, parentName }: ConceptItemProps) => {
  const { source } = concept;
  return (
    <StyledConceptItem>
      <StyledConceptHeader>
        <StyledConceptName>{concept.name}</StyledConceptName>
        <StatusBadge status={concept.learning_status} />
      </StyledConceptHeader>
      <StyledConceptText>{concept.description}</StyledConceptText>
      <StyledConceptText>{concept.explanation}</StyledConceptText>
      {source && (
        <StyledConceptMeta>
          Source skill: {source.skill.name}
          {source.similarity !== null && ` (${Math.round(source.similarity * 100)}% similar)`}
        </StyledConceptMeta>
      )}
      {parentName && <StyledConceptMeta>Parent: {parentName}</StyledConceptMeta>}
    </StyledConceptItem>
  );
};
