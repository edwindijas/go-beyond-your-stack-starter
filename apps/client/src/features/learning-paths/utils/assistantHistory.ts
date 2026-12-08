import {
  ASSISTANT_LIMITS,
  type AssistantMessage,
  type AssistantRole,
} from '../schemas/assistantSchemas';

/** One message of the on-screen conversation. */
export interface ChatMessage {
  id: string;
  role: AssistantRole;
  content: string;
}

/**
 * The part of the conversation to send to the server. The server rejects
 * requests above its limits, so this keeps the newest messages that fit:
 * each message is cut to the per-message limit, at most `maxMessages` are kept,
 * and the oldest are dropped until the total fits. The last message is always kept.
 */
export const buildHistory = (messages: readonly ChatMessage[]): AssistantMessage[] => {
  const capped = messages
    .filter((m) => m.content.trim() !== '')
    .map<AssistantMessage>((m) => ({
      role: m.role,
      content: m.content.slice(0, ASSISTANT_LIMITS.maxMessageChars),
    }))
    .slice(-ASSISTANT_LIMITS.maxMessages);
  let total = capped.reduce((sum, m) => sum + m.content.length, 0);
  while (capped.length > 1 && total > ASSISTANT_LIMITS.maxTotalChars) {
    const dropped = capped.shift();
    total -= dropped?.content.length ?? 0;
  }
  return capped;
};

/** The code to attach, cut to the server limit. Blank code is left out. */
export const limitCode = (code: string): string | undefined =>
  code.trim() === '' ? undefined : code.slice(0, ASSISTANT_LIMITS.maxCodeChars);
