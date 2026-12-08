/** The fields of a task definition that the intro is built from. */
export interface TaskIntroDefinition {
  tags: readonly string[];
  difficulty: string;
  estimated_minutes: number;
}

/**
 * Builds the "About this task" text from tags, difficulty, estimated minutes and
 * the concept name. It never uses the description or question. A later
 * LLM-generated text can replace this function.
 */
export const buildTaskIntro = (definition: TaskIntroDefinition, conceptName: string): string => {
  const tags = definition.tags.map((t) => t.trim()).filter((t) => t !== '');
  const topics = tags.length > 0 ? ` It touches on ${tags.join(', ')}.` : '';
  return (
    `This ${definition.difficulty} task practises ${conceptName}.` +
    ` Plan for about ${definition.estimated_minutes} minutes.${topics}`
  );
};
