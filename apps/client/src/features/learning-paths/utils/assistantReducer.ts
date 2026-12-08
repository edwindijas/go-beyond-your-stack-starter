import type { ChatMessage } from './assistantHistory';

/**
 * - initializing: loading the first explanation of the task
 * - ready: waiting for the learner
 * - sending: the learner's message is submitted
 * - responding: the request is in flight and the assistant is answering
 * - error: the last request failed and can be retried
 */
export type AssistantStatus = 'initializing' | 'ready' | 'sending' | 'responding' | 'error';

export interface AssistantState {
  messages: ChatMessage[];
  status: AssistantStatus;
  error: string | null;
}

export type AssistantAction =
  | { type: 'user-sent'; message: ChatMessage }
  | { type: 'retry' }
  | { type: 'requested' }
  | { type: 'replied'; message: ChatMessage }
  | { type: 'failed'; error: string };

export const initialAssistantState: AssistantState = {
  messages: [],
  status: 'initializing',
  error: null,
};

export const assistantReducer = (
  state: AssistantState,
  action: AssistantAction,
): AssistantState => {
  switch (action.type) {
    case 'user-sent':
      return { messages: [...state.messages, action.message], status: 'sending', error: null };
    case 'retry':
      return {
        ...state,
        status: state.messages.length === 0 ? 'initializing' : 'sending',
        error: null,
      };
    case 'requested':
      return { ...state, status: state.status === 'initializing' ? 'initializing' : 'responding' };
    case 'replied':
      return { messages: [...state.messages, action.message], status: 'ready', error: null };
    case 'failed':
      return { ...state, status: 'error', error: action.error };
  }
};

/** True while a request is running. */
export const isBusy = (status: AssistantStatus): boolean =>
  status === 'initializing' || status === 'sending' || status === 'responding';
