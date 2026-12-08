import type { TaskWorkspaceOverview, VerificationResult } from '../../taskSchemas';

export const taskWorkspaceOverviewFixture: TaskWorkspaceOverview = {
  task: {
    id: 12,
    completed: false,
    completed_at: null,
    concept: {
      name: 'Memory Management',
      description: 'How memory is allocated.',
      level: 'advanced',
      category: 'memory',
    },
    definition: {
      title: 'Practise: Memory Management',
      type: 'code-writing',
      difficulty: 'advanced',
      estimated_minutes: 35,
      description: 'Description.',
      question: 'Question?',
      expected_outcome: 'Outcome.',
      hints: ['Hint one'],
      tags: ['memory'],
      languages: ['python', 'go'],
      reference_language: 'python',
      has_choice_question: true,
    },
  },
  path: { id: 3, name: 'C#', language: 'csharp' },
  access: 'current',
  current_task_id: 12,
  previous: { id: 11, title: 'Practise: Stacks', access: 'completed' },
  next: { id: 13, title: null, access: 'locked' },
  position: { index: 3, total: 12 },
};

export const verificationFixture: VerificationResult = {
  status: 'verified',
  outcome_achieved: true,
  feedback: 'Good work.',
  strengths: ['Clear'],
  improvements: [],
  suggestions: ['Add tests'],
  recommendations: [],
};
