import type { Question, Verdict } from '../../quizSchemas';
import { taskWorkspaceOverviewFixture } from './taskFixtures';

export const questionFixture: Question = {
  question: 'Which snippet starts a goroutine?',
  options: [
    { id: 'a', code: 'go f()' },
    { id: 'b', code: 'f()' },
  ],
};

export const incorrectVerdictFixture: Verdict = {
  correct: false,
  explanation: 'Calls: runs f synchronously.',
  task: null,
};

export const correctVerdictFixture: Verdict = {
  correct: true,
  explanation: 'Goroutines: runs f concurrently.',
  task: taskWorkspaceOverviewFixture,
};
