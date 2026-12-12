<!-- CODEGRAPH_START -->
## CodeGraph

In repositories indexed by CodeGraph (a `.codegraph/` directory exists at the repo root), reach for it BEFORE grep/find or reading files when you need to understand or locate code:

- **MCP tool** (when available): `codegraph_explore` answers most code questions in one call — the relevant symbols' verbatim source plus the call paths between them, including dynamic-dispatch hops grep can't follow. Name a file or symbol in the query to read its current line-numbered source. If it's listed but deferred, load it by name via tool search.
- **Shell** (always works): `codegraph explore "<symbol names or question>"` prints the same output.

If there is no `.codegraph/` directory, skip CodeGraph entirely — indexing is the user's decision.
<!-- CODEGRAPH_END -->

## UI Design (`closeloop.pen`) & Project Knowledge

- `closeloop.pen` (Pencil / pen.dev) is the **only** source of truth for user-facing UI; `docs/UI-KNOWLEDGE.md` maps its `S-*` frame IDs, reusable components, and 67 design tokens to `project/frontend/` routes, components, and `docs/` product specs.
- When adding or changing UI (in `closeloop.pen` or `project/frontend/`), read `docs/UI-KNOWLEDGE.md`, query `codegraph_explore` for the target route/components/domain rules, and inspect the matching `S-*` frame in `closeloop.pen` before editing.
- See root `AGENTS.md` for branching policy (never commit/push directly to `dev` or `main`) and Free-only widget branding rules.
