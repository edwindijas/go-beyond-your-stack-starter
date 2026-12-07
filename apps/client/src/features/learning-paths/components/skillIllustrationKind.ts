export type IllustrationKind =
  { kind: 'react' } | { kind: 'database' } | { kind: 'monogram'; text: string } | { kind: 'code' };

const MONOGRAMS: ReadonlyArray<readonly [RegExp, string]> = [
  [/typescript/, 'TS'],
  [/javascript|^js$|ecmascript/, 'JS'],
  [/python/, 'PY'],
  [/^go$|golang/, 'GO'],
  [/^java$/, 'JV'],
  [/kotlin/, 'KT'],
  [/swift/, 'SW'],
  [/rust/, 'RS'],
  [/c#|csharp/, 'C#'],
  [/c\+\+|cpp/, 'C++'],
  [/^c$/, 'C'],
  [/ruby/, 'RB'],
  [/php/, 'PHP'],
  [/html/, 'HTML'],
  [/css/, 'CSS'],
  [/node/, 'NODE'],
  [/docker/, 'DK'],
];

const DATABASE = /sql|postgres|mongo|redis|database|sqlite|dynamo|cassandra/;

/** Picks the illustration for a skill from its name, then its type. */
export const illustrationFor = (name: string, type: string): IllustrationKind => {
  const n = name.trim().toLowerCase();
  if (/react/.test(n)) {
    return { kind: 'react' };
  }
  if (DATABASE.test(n) || type === 'database') {
    return { kind: 'database' };
  }
  for (const [pattern, text] of MONOGRAMS) {
    if (pattern.test(n)) {
      return { kind: 'monogram', text };
    }
  }
  return { kind: 'code' };
};
