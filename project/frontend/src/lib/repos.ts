// Multi-repo per project (D-12…D-19). Mirrors backend/internal/application/repos.go.

export const REPO_PLATFORMS = ["web", "android", "ios", "backend", "shared"] as const;
export type RepoPlatform = (typeof REPO_PLATFORMS)[number];

export type RepoRoute = { platform: RepoPlatform; path: string };

export const OFF_LIMIT_PRESETS = [
  {
    id: "billing",
    label: "Billing & Payments",
    description: "Stripe, Polar, checkout, subscription plans, and pricing logic",
  },
  {
    id: "migrations",
    label: "Database Migrations",
    description: "SQL migrations, database schemas, and destructive table changes",
  },
  {
    id: "auth",
    label: "Login & Permissions",
    description: "OAuth, session tokens, password hashing, and access control",
  },
  {
    id: "secrets",
    label: "Environment & Secrets",
    description: ".env files, API keys, and credentials",
  },
  {
    id: "ci_cd",
    label: "Deployment & CI/CD",
    description: "GitHub Actions, GitLab CI, Dockerfiles, and release scripts",
  },
] as const;

export type RepoCodeEntry = {
  id: string;
  project_id: string;
  repo_id: string;
  file_path: string;
  kind: string;
  source?: "code" | "user";
  route_pattern: string;
  symbols: string[];
  summary: string;
  score?: number;
};

export type AutoprModelOption = {
  id: string;
  label: string;
  subtitle: string;
  category: "auto" | "fast" | "balanced" | "flagship";
  min_plan: "indie" | "studio";
  cost_cap_cents: number;
  default_cents: number;
};

export const AUTOPR_MODEL_CATALOG: AutoprModelOption[] = [
  {
    id: "auto",
    label: "Auto (Recommended)",
    subtitle: "Automatically picks the best model included in your plan",
    category: "auto",
    min_plan: "indie",
    cost_cap_cents: 0,
    default_cents: 0,
  },
  {
    id: "claude-3-5-haiku-latest",
    label: "Claude Haiku",
    subtitle: "Fast Fix · Best for copy, styling, and simple single-file UI bugs",
    category: "fast",
    min_plan: "indie",
    cost_cap_cents: 75,
    default_cents: 20,
  },
  {
    id: "gemini-2.5-flash",
    label: "Gemini 2.5 Flash",
    subtitle: "Fast Fix · High-speed, large-context fixes for web and mobile components",
    category: "fast",
    min_plan: "indie",
    cost_cap_cents: 75,
    default_cents: 20,
  },
  {
    id: "gpt-4.1-mini",
    label: "GPT-4.1 Mini",
    subtitle: "Fast Fix · Quick, reliable structured code and test patches",
    category: "fast",
    min_plan: "indie",
    cost_cap_cents: 75,
    default_cents: 20,
  },
  {
    id: "claude-sonnet-4-5",
    label: "Claude Sonnet",
    subtitle: "Balanced Coding · Best for multi-file features, state, and API bugs",
    category: "balanced",
    min_plan: "indie",
    cost_cap_cents: 200,
    default_cents: 50,
  },
  {
    id: "claude-opus-4-5",
    label: "Claude Opus",
    subtitle: "Deep Reasoning · Maximum accuracy for complex logic & architecture bugs",
    category: "flagship",
    min_plan: "studio",
    cost_cap_cents: 500,
    default_cents: 120,
  },
  {
    id: "fable",
    label: "Fable",
    subtitle: "Deep Reasoning · Specialized full-stack & cross-repo synthesis model",
    category: "flagship",
    min_plan: "studio",
    cost_cap_cents: 500,
    default_cents: 120,
  },
  {
    id: "o3",
    label: "OpenAI o3",
    subtitle: "Deep Reasoning · Step-by-step chain-of-thought root cause solver",
    category: "flagship",
    min_plan: "studio",
    cost_cap_cents: 500,
    default_cents: 120,
  },
  {
    id: "gemini-2.5-pro",
    label: "Gemini 2.5 Pro",
    subtitle: "Deep Reasoning · Deep multi-repo context & test generation",
    category: "flagship",
    min_plan: "studio",
    cost_cap_cents: 500,
    default_cents: 120,
  },
];

export function autoprModelLabel(modelId?: string | null) {
  const id = (modelId || "auto").toLowerCase();
  return AUTOPR_MODEL_CATALOG.find((m) => m.id.toLowerCase() === id)?.label || modelId || "Auto";
}

export type ProjectRepo = {
  id: string;
  project_id: string;
  installation_id: number;
  account_login: string;
  full_name: string;
  default_branch: string;
  is_fallback: boolean;
  routing_paused: boolean;
  provider?: "github" | "gitlab";
  routes: RepoRoute[];
  created_at: string;
  app_summary?: string;
  business_rules?: string;
  off_limits?: string[];
  custom_off_limits?: string;
  verify_command?: string;
  preferred_model?: string;
  tech_stack?: string[];
  brief_confirmed?: boolean;
  index_status?: "none" | "indexing" | "ready" | "failed";
  indexed_files_count?: number;
  last_indexed_at?: string;
};

export type ReposResponse = {
  repos: ProjectRepo[];
  usage: { used: number; limit: number };
  plan: string;
  allow_cross_repo_read: boolean;
  models?: AutoprModelOption[];
};

const LABEL: Record<string, string> = {
  web: "Web",
  android: "Android",
  ios: "iOS",
  backend: "Backend",
  shared: "Shared",
};

export function repoPlatformLabel(p: string) {
  return LABEL[p] || p;
}

/** "bearbudget-web" from "herlangga/bearbudget-web". */
export function shortRepo(fullName: string) {
  return fullName.split("/").pop() || fullName;
}

/** "3 of 5 repos"; unlimited plans read "3 repos". */
export function repoCounter(used: number, limit: number) {
  return limit === 0 ? `${used} repo${used === 1 ? "" : "s"}` : `${used} of ${limit} repos`;
}

export function repoLimitReached(used: number, limit: number) {
  return limit > 0 && used >= limit;
}

const NEXT_PLAN: Record<string, { name: string; repos: number } | undefined> = {
  free: { name: "Indie", repos: 5 },
  indie: { name: "Studio", repos: 10 },
};

/** Card subtitle; switches to the limit copy when the plan is full (S-13 v2 dmcSk). */
export function repositoriesSubtitle(plan: string, used: number, limit: number) {
  if (repoLimitReached(used, limit)) {
    const next = NEXT_PLAN[plan];
    const planName = plan.charAt(0).toUpperCase() + plan.slice(1);
    if (next) {
      return `${planName} includes ${limit} repos per project. Upgrade to ${next.name} for ${next.repos}.`;
    }
  }
  return "Reports route to a repo by platform. Platforms with no repo go to the fallback.";
}

/** Which repo a platform routes to today, if any (for conflict hints in the add modal). */
export function platformOwner(repos: ProjectRepo[], platform: string, exceptRepoId = "") {
  return repos.find((r) => r.id !== exceptRepoId && r.routes.some((rt) => rt.platform === platform));
}

/** Platforms a repo serves; the fallback also serves platforms nobody else routes. */
export function repoServes(repos: ProjectRepo[], repoId: string): Set<string> {
  const served = new Set<string>();
  const routed = new Set<string>();
  for (const r of repos) {
    for (const rt of r.routes) {
      routed.add(rt.platform);
      if (r.id === repoId) served.add(rt.platform);
    }
  }
  const repo = repos.find((r) => r.id === repoId);
  if (repo?.is_fallback) {
    for (const p of REPO_PLATFORMS) if (!routed.has(p)) served.add(p);
  }
  return served;
}

/** S-09 v2: who gets notified when marking fixed, given the cross-platform checkbox. */
export function fixedNotifyPlan(
  coverage: { covered: Record<string, number>; uncovered: Record<string, number> } | undefined,
  notifyAll: boolean,
) {
  const covered = coverage?.covered || {};
  const uncovered = coverage?.uncovered || {};
  const sum = (m: Record<string, number>) => Object.values(m).reduce((a, b) => a + b, 0);
  const coveredCount = sum(covered);
  const total = coveredCount + sum(uncovered);
  const hasGap = Object.keys(uncovered).length > 0;
  return {
    hasGap,
    notified: notifyAll || !hasGap ? total : coveredCount,
    total,
    platforms: notifyAll || !hasGap ? [] : Object.keys(covered),
  };
}
