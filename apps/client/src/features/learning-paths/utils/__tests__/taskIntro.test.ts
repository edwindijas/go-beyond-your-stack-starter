import { describe, expect, it } from 'vitest';
import { buildTaskIntro } from '../taskIntro';

describe('buildTaskIntro', () => {
  it('uses concept, difficulty, minutes and tags', () => {
    const text = buildTaskIntro(
      { tags: ['memory', 'stack'], difficulty: 'advanced', estimated_minutes: 35 },
      'Memory Management',
    );
    expect(text).toContain('Memory Management');
    expect(text).toContain('advanced');
    expect(text).toContain('35');
    expect(text).toContain('memory, stack');
  });

  it('omits the topics sentence without tags', () => {
    const text = buildTaskIntro({ tags: [], difficulty: 'basic', estimated_minutes: 5 }, 'Loops');
    expect(text).not.toContain('touches on');
  });
});
