export type ConceptLevel = 'basic' | 'intermediate' | 'advanced';

export const CONCEPT_LEVELS: readonly ConceptLevel[] = ['basic', 'intermediate', 'advanced'];

/** Minimal structural shape needed for grouping and parent lookup. */
export interface GroupableConcept {
  id: number;
  name: string;
  level: ConceptLevel;
  parent_id: number | null;
  learning_status: string;
}

export type ConceptsByLevel<T extends GroupableConcept> = Record<ConceptLevel, T[]>;

/**
 * Groups concepts by level. Inside each group, concepts whose status is not
 * `ignore` come first, then `ignore` concepts. Input order is kept inside
 * each part.
 */
export const groupByLevel = <T extends GroupableConcept>(
  concepts: readonly T[],
): ConceptsByLevel<T> => {
  const active: ConceptsByLevel<T> = { basic: [], intermediate: [], advanced: [] };
  const ignored: ConceptsByLevel<T> = { basic: [], intermediate: [], advanced: [] };

  for (const concept of concepts) {
    const target = concept.learning_status === 'ignore' ? ignored : active;
    target[concept.level].push(concept);
  }

  return {
    basic: [...active.basic, ...ignored.basic],
    intermediate: [...active.intermediate, ...ignored.intermediate],
    advanced: [...active.advanced, ...ignored.advanced],
  };
};

/** Builds an id -> name map, built once per response. */
export const buildParentNameLookup = (
  concepts: readonly Pick<GroupableConcept, 'id' | 'name'>[],
): ReadonlyMap<number, string> => new Map(concepts.map((c) => [c.id, c.name]));

/** Returns the parent's name, or undefined when there is no parent or it is unknown. */
export const getParentName = (
  concept: Pick<GroupableConcept, 'parent_id'>,
  lookup: ReadonlyMap<number, string>,
): string | undefined => (concept.parent_id === null ? undefined : lookup.get(concept.parent_id));
