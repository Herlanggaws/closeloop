# Report test run — 2026-12-07T061920Z

Branch: feat/sentry-enrich-e5 @ (E-5 commit pending)
Result: PASS
Duration: ~69s

## Summary

- Suite: Playwright report UI (`R-UI-01`…`R-UI-25`, 24 tests)
- Base URL: `http://localhost:3000`
- API: `http://localhost:8080` (backend restarted from this worktree before run)
- Command: `cd project/frontend && pnpm test:e2e`
- Note: First run reused a stale API binary without `sentry` on ticket detail; failed 6/24 (R-UI-25). After migrate + restart backend, 24/24 passed.

## Next human action

- None