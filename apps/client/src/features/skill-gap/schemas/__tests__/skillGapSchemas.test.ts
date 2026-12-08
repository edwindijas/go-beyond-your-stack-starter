import { gapAnalysisSchema, targetSkillsSchema } from '../skillGapSchemas';

const counts = { total: 1, new: 0, adapt_and_fill_gaps: 1, ignore: 0 };
const empty = { total: 0, new: 0, adapt_and_fill_gaps: 0, ignore: 0 };

const valid = () => ({
  target_skill: { id: 7, name: 'Python', language: 'python' },
  summary: counts,
  levels: { basic: counts, intermediate: empty, advanced: empty },
  concepts: [
    {
      id: 12,
      name: 'Variables',
      description: 'Named storage for values.',
      level: 'basic',
      category: 'variables-and-constants',
      parent_id: null,
      learning_status: 'adapt_and_fill_gaps',
      explanation: 'You know JavaScript.',
      source: {
        skill: { id: 3, name: 'JavaScript', level: 'advanced' },
        similarity: 0.75,
        source_construct: 'javascript.variables',
        target_construct: 'python.variables',
      },
    },
  ],
});

type Loose = { concepts: Record<string, unknown>[] };

describe('gapAnalysisSchema', () => {
  it('accepts a valid response', () => {
    expect(gapAnalysisSchema.safeParse(valid()).success).toBe(true);
  });

  it('accepts a null source and an own-skill source without similarity', () => {
    const data = valid() as Loose;
    data.concepts[0].source = null;
    expect(gapAnalysisSchema.safeParse(data).success).toBe(true);
    data.concepts[0].source = {
      skill: { id: 7, name: 'Python', level: 'basic' },
      similarity: null,
      source_construct: null,
      target_construct: null,
    };
    expect(gapAnalysisSchema.safeParse(data).success).toBe(true);
  });

  it('rejects an unknown learning status', () => {
    const data = valid() as Loose;
    data.concepts[0].learning_status = 'maybe';
    expect(gapAnalysisSchema.safeParse(data).success).toBe(false);
  });

  it('rejects a missing summary and a bad level', () => {
    const withoutSummary: Partial<ReturnType<typeof valid>> = valid();
    delete withoutSummary.summary;
    expect(gapAnalysisSchema.safeParse(withoutSummary).success).toBe(false);
    const data = valid() as Loose;
    data.concepts[0].level = 'expert';
    expect(gapAnalysisSchema.safeParse(data).success).toBe(false);
  });

  it('rejects non-object data', () => {
    expect(gapAnalysisSchema.safeParse(null).success).toBe(false);
    expect(gapAnalysisSchema.safeParse([]).success).toBe(false);
  });
});

describe('targetSkillsSchema', () => {
  it('accepts a list of skills and rejects bad items', () => {
    expect(targetSkillsSchema.safeParse([{ id: 1, name: 'Go', type: 'language' }]).success).toBe(
      true,
    );
    expect(targetSkillsSchema.safeParse([{ id: '1', name: 'Go' }]).success).toBe(false);
  });
});
