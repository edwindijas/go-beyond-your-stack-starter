import type { TaskWorkspaceOverview } from '../../../schemas/taskSchemas';

export const makeWorkspaceOverview = (
  overrides: Partial<TaskWorkspaceOverview> = {},
): TaskWorkspaceOverview => ({
  task: {
    id: 2,
    completed: false,
    completed_at: null,
    concept: { name: 'Loops', description: 'Repeat work.', level: 'basic', category: 'control' },
    definition: {
      title: 'Practise loops',
      type: 'code-writing',
      difficulty: 'basic',
      estimated_minutes: 20,
      description: 'Write a loop.',
      question: 'Which loops exist?',
      expected_outcome: 'A working loop.',
      hints: ['Think about for'],
      tags: [],
      languages: ['python', 'go'],
      reference_language: 'python',
      has_choice_question: false,
    },
  },
  path: { id: 7, name: 'Go path', language: 'go' },
  access: 'current',
  current_task_id: 2,
  previous: { id: 1, title: 'Variables', access: 'completed' },
  next: { id: 3, title: null, access: 'locked' },
  position: { index: 2, total: 5 },
  ...overrides,
});
