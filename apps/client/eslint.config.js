import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import reactHooks from 'eslint-plugin-react-hooks';
import globals from 'globals';
import tseslint from 'typescript-eslint';

const STYLED_TAGS = [
  "[tag.object.name='styled']",
  "[tag.callee.name='styled']",
  "[tag.callee.object.object.name='styled']",
];

// Every styled component declaration must be named `Styled*`.
const styledPrefixRules = STYLED_TAGS.map((tag) => ({
  selector: `VariableDeclarator[id.name!=/^Styled/] > TaggedTemplateExpression${tag}`,
  message: 'Styled components must be named with the `Styled` prefix (for example StyledCard).',
}));

// Styled components live in `<Name>.styles.ts`, not in component files.
const styledLocationRules = [
  ...STYLED_TAGS.map((tag) => ({
    selector: `TaggedTemplateExpression${tag}`,
    message: 'Define styled components in a separate `<Name>.styles.ts` file.',
  })),
  {
    selector:
      "ImportDeclaration[source.value='styled-components'] ImportSpecifier[imported.name='css']",
    message: 'Define css helpers in a separate `<Name>.styles.ts` file.',
  },
];

const noDefaultExport = {
  selector: 'ExportDefaultDeclaration',
  message: 'Use named exports. Default exports are allowed only in stories and tool config files.',
};

export default tseslint.config(
  { ignores: ['dist', 'storybook-static', 'node_modules'] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    files: ['**/*.{ts,tsx}'],
    languageOptions: { globals: globals.browser },
    plugins: { 'react-hooks': reactHooks },
    rules: reactHooks.configs.recommended.rules,
  },
  {
    // Dependency rules. Cross-folder imports use the `@/` alias, so blocking the alias
    // blocks the boundary. Inside a folder, use relative imports.
    files: ['src/features/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            { group: ['@/app', '@/app/**'], message: 'Features must not import app.' },
            {
              // Exception: the auth feature's public index (route guards) may be used by
              // other features. Its internals stay private.
              group: ['@/features/**', '!@/features/auth'],
              message: 'Features must not import other features (only @/features/auth is allowed).',
            },
          ],
        },
      ],
    },
  },
  {
    files: ['src/components/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['@/app', '@/app/**', '@/features/**', '@/layout/**', '@/components/**'],
              message: 'components may import only theme (and relative siblings).',
            },
          ],
        },
      ],
    },
  },
  {
    files: ['src/layout/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            {
              group: ['@/app', '@/app/**', '@/features/**', '@/components/**', '@/layout/**'],
              message: 'layout may import only theme (and relative siblings).',
            },
          ],
        },
      ],
    },
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    rules: { 'no-restricted-syntax': ['error', noDefaultExport, ...styledPrefixRules] },
  },
  {
    files: ['src/**/*.tsx'],
    ignores: ['src/**/*.test.tsx', 'src/**/*.stories.tsx'],
    rules: {
      'no-restricted-syntax': [
        'error',
        noDefaultExport,
        ...styledPrefixRules,
        ...styledLocationRules,
      ],
    },
  },
  {
    // Storybook CSF requires a default `meta` export.
    files: ['src/**/*.stories.tsx'],
    rules: { 'no-restricted-syntax': ['error', ...styledPrefixRules] },
  },
  prettier,
);
