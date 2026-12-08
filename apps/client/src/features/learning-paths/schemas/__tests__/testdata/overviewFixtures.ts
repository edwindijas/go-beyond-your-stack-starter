import type {
  Overview,
  Progress,
  StartResponse,
  StartResult,
  TaskItem,
  TaskOverview,
} from '../../overviewSchemas';

export const progressFixture: Progress = {
  total_tasks: 4,
  completed_tasks: 1,
  remaining_tasks: 3,
  progress_percentage: 25,
  last_activity_at: '2026-01-02T10:00:00Z',
};

const concept = {
  id: 11,
  name: 'Goroutines',
  description: 'Lightweight threads',
  level: 'basic' as const,
  category: 'concurrency',
};

export const taskFixture: TaskItem = {
  id: 7,
  position: 1,
  status: 'current',
  completed: false,
  completed_at: null,
  concept,
  task: {
    title: 'Spawn a goroutine',
    difficulty: 'easy',
    estimated_minutes: 20,
    expected_outcome: 'A goroutine prints a line',
    type: 'exercise',
  },
};

export const overviewFixture: Overview = {
  path: {
    id: 4,
    skill: { id: 2, name: 'Go', type: 'language', language: 'go' },
    completed: false,
    started_at: '2026-01-01T09:00:00Z',
  },
  course: {
    name: 'Go',
    description: 'Learn Go',
    language: 'go',
    difficulty: 'basic',
    scope: { tasks: 4, concepts: 3, estimated_minutes: 120, original_minutes: 150 },
  },
  gap: {
    empty: false,
    existing_skills: [{ name: 'Python', level: 'advanced' }],
    target_skill: { id: 2, name: 'Go' },
    current_level: 'advanced',
    target_level: 'intermediate',
    groups: {
      basic: [
        {
          ...concept,
          learning_status: 'new',
          learning_action: 'learn',
          explanation: 'Differs from threads',
          addressed: true,
        },
      ],
      intermediate: [],
      advanced: [],
    },
    known: [],
    how_addressed: 'By tasks',
  },
  analysis: {
    summary: { covered: 1, adapt: 1, new: 1, total: 3 },
    covered: [
      {
        id: 10,
        name: 'Variables',
        description: 'Name a value',
        category: 'core',
        required_level: 'basic',
        classification: 'no_need',
        explanation: 'You already know Python at advanced level.',
        existing_skill: 'Python',
        current_level: 'advanced',
        similarity: 0.95,
        tasks: 0,
        original_minutes: 0,
        adjusted_minutes: 0,
      },
    ],
    adapt: [
      {
        id: 12,
        name: 'Structs',
        description: 'Group fields',
        category: 'types',
        required_level: 'basic',
        classification: 'adapt',
        explanation: 'You know Python classes. Learn how Go does it.',
        existing_skill: 'Python',
        current_level: 'advanced',
        similarity: 0.7,
        tasks: 2,
        original_minutes: 60,
        adjusted_minutes: 30,
      },
    ],
    new: [
      {
        id: 11,
        name: 'Goroutines',
        description: 'Lightweight threads',
        category: 'concurrency',
        required_level: 'basic',
        classification: 'new',
        explanation: 'No applicable knowledge was found, so this is new.',
        existing_skill: null,
        current_level: null,
        similarity: null,
        tasks: 2,
        original_minutes: 90,
        adjusted_minutes: 90,
      },
    ],
    complete: false,
  },
  progress: progressFixture,
  stage: 'basic',
  action: 'continue',
  next_task_id: 7,
};

export const taskOverviewFixture: TaskOverview = {
  task: taskFixture,
  detail: { description: 'Learn it', question: 'Which one?', hints: ['Think'] },
  path: { id: 4, name: 'Go' },
  progress: progressFixture,
  current: taskFixture,
  previous_task_id: null,
  next_task_id: 8,
  upcoming: [],
  completed: [],
  structure: [
    {
      category: 'concurrency',
      level: 'basic',
      total: 1,
      completed: 0,
      concepts: [{ id: 11, name: 'Goroutines', completed: false }],
    },
  ],
};

export const startResultFixture: StartResult = {
  path: overviewFixture.path!,
  created: true,
  task_count: 4,
  next_task_id: 7,
};

// The server also sends `updated_at`, which the schema drops.
const startResponseBody = {
  ...overviewFixture.path!,
  updated_at: '2026-01-01T09:00:00Z',
  created: true,
  task_count: 4,
  next_task_id: 7,
};

/** `startResultFixture` as the server sends it: path fields at the top level. */
export const startResponseFixture: StartResponse = startResponseBody;
