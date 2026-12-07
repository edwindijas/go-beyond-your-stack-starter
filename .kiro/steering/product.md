# Product

"Go beyond your stack" is a solo hackathon entry (Proxify Hackathons, 2026). It is a service that helps a developer learn skills in an unfamiliar stack. The solution is built in Go.

## Five core capabilities (all must work in the demo)
1. **Skill profile**: store a user's skills, levels, experience and goal (role, project or new stack).
2. **Gap analysis**: list skills missing for the goal, starting from the skill graph (`skills.json`). Skills can be added or removed.
3. **Learning path**: show the path to reach the missing skills.
4. **Progress check**: report when a step is done, what comes next, and what happens if the path changes.
5. **Agent feature**: show how an LLM/agent changes the experience. It must degrade gracefully when an LLM call fails.

## Current state
- `status` feature (`GET /api/status`) and `skills` feature (sqlc/Postgres repository, routes under `/api/skills`) exist.
- A language-independent **programming concepts catalogue** lives in `apps/server/data/programming/` (JSON per concept, with comparison and snippet files per language). It is checked by the `catalogue` package and `validate-catalogue`.
- `apps/client` is a React scaffold (shell layout, theme, Storybook components, a `dashboard` feature that shows "Hello world"). None of the five capabilities has a UI yet. `tools/check_snippets.py` checks code snippets in question files.

## Judging and rules
- Judged on idiomatic Go code, and on the agent feature, including LLM failure handling.
- Never commit secrets (keys, tokens, `.env` values). Only `.env.example` with non-secret defaults.
- Decisions are logged in `.worklog/README.md` format: IDs `D1`, `D2`, ..., logged in the same commit as the first code that carries them. Commits that carry a decision end with a `Decision: Dn` trailer.
- Do not squash, rebase or force-push. Keep log entries free of personal details.
- No client data (data that belongs to a client of your employer) in the repo, video or examples. Frontend code in `apps/client` is part of this project.
