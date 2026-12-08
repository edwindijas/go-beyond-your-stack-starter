import { useMutation } from '@tanstack/react-query';
import { useCallback, useEffect, useReducer, useRef } from 'react';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../api/learningPathsApi';
import type { AssistantMessage } from '../schemas/assistantSchemas';
import { buildHistory, limitCode, type ChatMessage } from '../utils/assistantHistory';
import {
  assistantReducer,
  initialAssistantState,
  type AssistantStatus,
} from '../utils/assistantReducer';

/** The learner's current solution, read when a message is sent. */
export interface AssistantDraft {
  language: string;
  code: string;
}

export interface UseLearningAssistantOptions {
  pathId: number;
  taskId: number;
  /** Returns the latest draft. A function, so typing does not re-render the assistant. */
  getDraft?: () => AssistantDraft;
}

export interface LearningAssistant {
  messages: ChatMessage[];
  status: AssistantStatus;
  error: string | null;
  /** Sends a question. Ignored while a request runs or when the text is blank. */
  send: (text: string, includeCode: boolean) => void;
  /** Repeats the request that failed. */
  retry: () => void;
}

const GENERIC_ERROR = 'The assistant could not answer. Please try again.';

const errorText = (error: unknown): string => {
  if (error instanceof ApiError) {
    return error.isNetworkError
      ? 'Could not reach the server. Check your connection.'
      : error.message;
  }
  return GENERIC_ERROR;
};

interface ChatVariables {
  messages: ChatMessage[];
  includeCode: boolean;
}

/**
 * Chat state of the learning assistant. The conversation lives in this hook
 * only: the server stores nothing, so each request carries the history, and a
 * reload starts a new conversation. The first request, with no messages, asks
 * the assistant to introduce the task.
 */
export const useLearningAssistant = ({
  pathId,
  taskId,
  getDraft,
}: UseLearningAssistantOptions): LearningAssistant => {
  const [state, dispatch] = useReducer(assistantReducer, initialAssistantState);
  const nextId = useRef(0);
  const inFlight = useRef(false);
  const started = useRef(false);
  const lastIncludeCode = useRef(false);

  const mutation = useMutation<AssistantMessage, Error, ChatVariables>({
    mutationFn: ({ messages, includeCode }) => {
      dispatch({ type: 'requested' });
      // The language is always sent, so the introduction matches the selected
      // language too. The code is sent only when the learner asks for it.
      const draft = getDraft?.();
      const code = includeCode && draft ? limitCode(draft.code) : undefined;
      return learningPathsApi.chatWithAssistant(pathId, taskId, {
        messages: buildHistory(messages),
        ...(draft?.language ? { language: draft.language } : {}),
        ...(code ? { code } : {}),
      });
    },
    onSuccess: (reply) => {
      nextId.current += 1;
      dispatch({
        type: 'replied',
        message: { id: `a${nextId.current}`, role: 'assistant', content: reply.content },
      });
    },
    onError: (error) => dispatch({ type: 'failed', error: errorText(error) }),
    onSettled: () => {
      inFlight.current = false;
    },
  });
  const { mutate } = mutation;

  const request = useCallback(
    (messages: ChatMessage[], includeCode: boolean) => {
      if (inFlight.current) return;
      inFlight.current = true;
      lastIncludeCode.current = includeCode;
      mutate({ messages, includeCode });
    },
    [mutate],
  );

  // The introduction runs once per mount. The ref also survives the double
  // effect run of React strict mode, so it is not requested twice.
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    request([], false);
  }, [request]);

  const send = useCallback(
    (text: string, includeCode: boolean) => {
      const content = text.trim();
      if (content === '' || state.status !== 'ready' || inFlight.current) return;
      nextId.current += 1;
      const message: ChatMessage = { id: `u${nextId.current}`, role: 'user', content };
      dispatch({ type: 'user-sent', message });
      request([...state.messages, message], includeCode);
    },
    [request, state.messages, state.status],
  );

  const retry = useCallback(() => {
    if (state.status !== 'error' || inFlight.current) return;
    dispatch({ type: 'retry' });
    request(state.messages, lastIncludeCode.current);
  }, [request, state.messages, state.status]);

  return { messages: state.messages, status: state.status, error: state.error, send, retry };
};
