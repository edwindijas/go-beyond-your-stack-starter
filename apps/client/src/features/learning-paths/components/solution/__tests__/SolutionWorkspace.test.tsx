import { EditorView } from '@codemirror/view';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { ThemeProvider } from 'styled-components';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/features/auth';
import { theme } from '@/theme';
import { learningPathsApi } from '../../../api/learningPathsApi';
import type { TaskDefinition } from '../../../schemas/taskSchemas';
import { interfacesFor } from '../workspaceRegistry';
import { SolutionWorkspace, type SolutionWorkspaceProps } from '../SolutionWorkspace';

const definition: TaskDefinition = {
  title: 'Practise',
  type: 'code-writing',
  difficulty: 'basic',
  estimated_minutes: 20,
  description: 'd',
  question: 'q',
  expected_outcome: 'o',
  hints: [],
  tags: [],
  languages: ['python', 'go'],
  reference_language: 'python',
  has_choice_question: false,
};

const submissionResponse = {
  id: 1,
  language: 'python',
  status: 'pending' as const,
  created_at: '2026-01-01T00:00:00Z',
};

const setup = (props: Partial<SolutionWorkspaceProps> = {}) => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const view = render(
    <QueryClientProvider client={client}>
      <ThemeProvider theme={theme}>
        <MemoryRouter>
          <SolutionWorkspace
            pathId={3}
            taskId={5}
            completed={false}
            nextTaskId={6}
            definition={definition}
            {...props}
          />
        </MemoryRouter>
      </ThemeProvider>
    </QueryClientProvider>,
  );
  return { ...view, client };
};

const editorView = (container: HTMLElement) => EditorView.findFromDOM(container)!;
const type = (container: HTMLElement, text: string) =>
  act(() => {
    const view = editorView(container);
    view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text } });
  });

describe('SolutionWorkspace', () => {
  beforeAll(() => {
    const rect = { x: 0, y: 0, width: 0, height: 0, top: 0, left: 0, right: 0, bottom: 0 };
    const rects = Object.assign([], { item: () => null });
    Range.prototype.getClientRects = () => rects as unknown as DOMRectList;
    Range.prototype.getBoundingClientRect = () => rect as DOMRect;
  });
  afterEach(() => vi.restoreAllMocks());

  it('selects interfaces from the registry', () => {
    expect(interfacesFor(definition)).toHaveLength(1);
    expect(interfacesFor({ type: 'code-writing', has_choice_question: true })).toHaveLength(2);
    expect(interfacesFor({ type: 'exercise', has_choice_question: true })).toHaveLength(1);
    expect(interfacesFor({ type: 'exercise', has_choice_question: false })).toHaveLength(0);
  });

  it('shows a message when no interface exists', () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    setup({ definition: { ...definition, type: 'exercise' } });
    expect(screen.getByRole('heading', { name: 'Your Solution' })).toBeInTheDocument();
    expect(screen.getByText(/no solution interface yet/)).toBeInTheDocument();
  });

  it('disables submit for blank code and sends the code with the language', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    const submit = vi.spyOn(learningPathsApi, 'submitCode').mockResolvedValue(submissionResponse);
    const { container } = setup();
    const button = screen.getByRole('button', { name: 'Submit for Review' });
    await waitFor(() => expect(button).toBeDisabled());
    type(container, '   ');
    expect(button).toBeDisabled();
    type(container, 'print(1)');
    expect(button).toBeEnabled();
    await userEvent.click(button);
    expect(submit).toHaveBeenCalledWith(3, 5, { language: 'python', code: 'print(1)' });
    expect(await screen.findByText(/received and waiting for review/i)).toBeInTheDocument();
    expect(screen.queryByText(/Task completed/)).not.toBeInTheDocument();
  });

  it('keeps the code and re-enables the button after an error', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    vi.spyOn(learningPathsApi, 'submitCode').mockRejectedValue(new Error('boom'));
    const { container } = setup();
    await waitFor(() => expect(screen.getByLabelText('Your solution')).toBeInTheDocument());
    type(container, 'x = 1');
    await userEvent.click(screen.getByRole('button', { name: 'Submit for Review' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('boom');
    expect(screen.getByRole('button', { name: 'Submit for Review' })).toBeEnabled();
    expect(editorView(container).state.doc.toString()).toBe('x = 1');
  });

  it('keeps drafts per language', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    const { container } = setup();
    await waitFor(() => expect(screen.getByLabelText('Your solution')).toBeInTheDocument());
    type(container, 'py');
    await userEvent.selectOptions(screen.getByLabelText('Language'), 'go');
    expect(editorView(container).state.doc.toString()).toBe('');
    type(container, 'go');
    await userEvent.selectOptions(screen.getByLabelText('Language'), 'python');
    expect(editorView(container).state.doc.toString()).toBe('py');
  });

  it('loads the latest submission once and disables submit when completed', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue({
      ...submissionResponse,
      language: 'go',
      code: 'package main',
    });
    const { container } = setup({ completed: true });
    await waitFor(() => expect(editorView(container).state.doc.toString()).toBe('package main'));
    expect(screen.getByLabelText('Language')).toHaveValue('go');
    expect(screen.getByText(/task is completed/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Submit for Review' })).toBeDisabled();
    expect(screen.getByText('Not reviewed yet')).toBeInTheDocument();
  });

  it('calls onLocked when the submission is refused with 403', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    vi.spyOn(learningPathsApi, 'submitCode').mockRejectedValue(
      new ApiError('locked', 403, false, { current_task_id: 2 }),
    );
    const onLocked = vi.fn();
    const { container } = setup({ onLocked });
    await waitFor(() => expect(screen.getByLabelText('Your solution')).toBeInTheDocument());
    type(container, 'x');
    await userEvent.click(screen.getByRole('button', { name: 'Submit for Review' }));
    await waitFor(() => expect(onLocked).toHaveBeenCalled());
  });

  it('shows the choice panel below the editor with the selected language', async () => {
    vi.spyOn(learningPathsApi, 'getLatestSubmission').mockResolvedValue(null);
    const getQuestion = vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue({
      question: 'Which one?',
      options: [{ id: 'a', code: 'code-a' }],
    });
    setup({ definition: { ...definition, has_choice_question: true } });
    expect(screen.getByRole('heading', { name: 'Check your understanding' })).toBeInTheDocument();
    expect(await screen.findByText('code-a')).toBeInTheDocument();
    expect(getQuestion).toHaveBeenCalledWith(3, 5, 'python');
    await userEvent.selectOptions(screen.getByLabelText('Language'), 'go');
    await waitFor(() => expect(getQuestion).toHaveBeenCalledWith(3, 5, 'go'));
  });

  it('shows only the choice panel for a non code task', async () => {
    const latest = vi.spyOn(learningPathsApi, 'getLatestSubmission');
    vi.spyOn(learningPathsApi, 'getQuestion').mockResolvedValue({
      question: 'Which one?',
      options: [{ id: 'a', code: 'code-a' }],
    });
    setup({ definition: { ...definition, type: 'quiz', has_choice_question: true } });
    expect(await screen.findByText('code-a')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Check your understanding' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Submit for Review' })).toBeNull();
    expect(latest).not.toHaveBeenCalled();
  });
});
