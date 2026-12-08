import { z } from 'zod';

/** Request limits. They mirror the server (`learning_assistant/services`). */
export const ASSISTANT_LIMITS = {
  maxMessages: 30,
  maxMessageChars: 4000,
  maxTotalChars: 40000,
  maxCodeChars: 20000,
} as const;

export const assistantRoleSchema = z.enum(['user', 'assistant']);

export const assistantMessageSchema = z.object({
  role: assistantRoleSchema,
  content: z.string(),
});

/** The `data` member of a successful chat response. */
export const assistantChatResponseSchema = z.object({ message: assistantMessageSchema });

export type AssistantRole = z.infer<typeof assistantRoleSchema>;
export type AssistantMessage = z.infer<typeof assistantMessageSchema>;

/**
 * Body of the chat request. Empty `messages` asks for the introduction of the
 * task. The server reads the task, concept and level itself.
 */
export interface AssistantChatRequest {
  messages: AssistantMessage[];
  code?: string;
  language?: string;
}
