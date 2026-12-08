const LABELS: Record<string, string> = {
  python: 'Python',
  java: 'Java',
  cpp: 'C++',
  c: 'C',
  go: 'Go',
  csharp: 'C#',
  javascript: 'JavaScript',
  typescript: 'TypeScript',
  rust: 'Rust',
  kotlin: 'Kotlin',
  swift: 'Swift',
  ruby: 'Ruby',
  php: 'PHP',
};

/** Display name of a language id. Unknown ids are shown as given. */
export const languageLabel = (id: string): string => LABELS[id] ?? id;
