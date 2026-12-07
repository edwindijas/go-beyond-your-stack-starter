# Frontend tests

This rule is mandatory for everything in `apps/client`. It overrides any other steering text that says tests sit directly beside the code.

## Location
- Every test file lives in a `__tests__/` subfolder of the folder that holds the code under test. Never place a test file directly in the code's folder.
- This covers unit, component, hook, API and property tests (`*.test.ts(x)` and `*.prop.test.ts(x)`).
- Stories (`*.stories.tsx`) are not tests and stay beside the component.
- Shared setup stays in `src/test/` (`setup.ts`). Fixtures and mocks live in a `testdata/` folder inside the `__tests__/` folder that uses them.

```
components/Card/
  Card.tsx
  Card.styles.ts
  Card.stories.tsx
  index.ts
  __tests__/
    Card.test.tsx
    Card.prop.test.tsx

features/<name>/hooks/
  useThing.ts
  __tests__/
    useThing.test.tsx
```

## Imports
- Tests import the code under test with a relative path to the parent folder (`../Card`) or with the `@/` alias for other folders.
- Do not import a test file from non-test code.

## Requirements
- A new or changed component, hook, API function, schema or page ships with its tests in the matching `__tests__/` folder.
- Every reusable component in `src/components` has a test in its `__tests__/` folder, as well as its story.
- Vitest must pick up `**/__tests__/**/*.test.ts(x)`. Keep the Vitest `include` pattern and the ESLint/tsconfig settings consistent with this layout.
- Run `npm run lint`, `typecheck` and `test` before finishing.
