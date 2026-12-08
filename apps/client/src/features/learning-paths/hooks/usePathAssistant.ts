import { useMutation } from '@tanstack/react-query';
import { useCallback, useEffect, useReducer, useRef } from 'react';
import { ApiError } from '@/features/auth';
import { learningPathsApi } from '../api/learningPathsApi';
import type { AssistantMessage } from '../schemas/assistantSchemas';
import { buildHistory, type ChatMessage } from '../utils/assistantHistory';
import {
  assistantReducer,
  initialAssistantState,
  type AssistantStatus,
} from '../utils/assistantReducer';

export interface PathAssistant {
  messages: ChatMessage[];
  status: AssistantStatus;
  error: string | null;
  /** Sends a question. Ignored while a request runs or when the text is blank. */
  send: (text: string) => void;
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

/**
 * Chat state of the learning path assistant. The conversation lives in this
 * hook only. The server stores nothing and builds the path context itself, so
 * each request carries only the history. The first request, with no messages,
 * asks for the summary of the path.
 */
export const usePathAssistant = (skillId: number): PathAssistant => {
  const [state, dispatch] = useReducer(assistantReducer, initialAssistantState);
  const nextId = useRef(0);
  const inFlight = useRef(false);
  const started = useRef(false);

  const mutation = useMutation<AssistantMessage, Error, ChatMessage[]>({
    mutationFn: (messages) => {
      dispatch({ type: 'requested' });
      return learningPathsApi.chatAboutPath(skillId, buildHistory(messages));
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
    (messages: ChatMessage[]) => {
      if (inFlight.current) return;
      inFlight.current = true;
      mutate(messages);
    },
    [mutate],
  );

  useEffect(() => {
    if (started.current) return;
    started.current = true;
    request([]);
  }, [request]);

  const send = useCallback(
    (text: string) => {
      const content = text.trim();
      if (content === '' || state.status !== 'ready' || inFlight.current) return;
      nextId.current += 1;
      const message: ChatMessage = { id: `u${nextId.current}`, role: 'user', content };
      dispatch({ type: 'user-sent', message });
      request([...state.messages, message]);
    },
    [request, state.messages, state.status],
  );

  const retry = useCallback(() => {
    if (state.status !== 'error' || inFlight.current) return;
    dispatch({ type: 'retry' });
    request(state.messages);
  }, [request, state.messages, state.status]);

  return { messages: state.messages, status: state.status, error: state.error, send, retry };
};
