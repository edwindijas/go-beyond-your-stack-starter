export type MessageBlock =
  { type: 'text'; text: string } | { type: 'code'; text: string; language: string };

const FENCE = /^```([^\n`]*)\n([\s\S]*?)(?:\n```[ \t]*(?:\n|$)|$)/;

/**
 * Splits a reply into prose and fenced code blocks. An unclosed fence runs to
 * the end of the text. The result is only rendered as React text, never as HTML.
 */
export const parseMessageBlocks = (content: string): MessageBlock[] => {
  const blocks: MessageBlock[] = [];
  let rest = content;
  let prose = '';
  const flush = () => {
    if (prose.trim() !== '') blocks.push({ type: 'text', text: prose.trim() });
    prose = '';
  };
  while (rest.length > 0) {
    const atLineStart = prose === '' || prose.endsWith('\n');
    const match = atLineStart ? FENCE.exec(rest) : null;
    if (match) {
      flush();
      blocks.push({ type: 'code', language: (match[1] ?? '').trim(), text: match[2] ?? '' });
      rest = rest.slice(match[0].length);
    } else {
      prose += rest[0];
      rest = rest.slice(1);
    }
  }
  flush();
  return blocks;
};
