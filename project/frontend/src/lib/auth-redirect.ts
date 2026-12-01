const DEFAULT_POST_AUTH_PATH = "/app/inbox";

/** Relative in-app path only — blocks open redirects via ?next=. */
export function safePostAuthPath(next: string | null | undefined): string {
  if (!next) return DEFAULT_POST_AUTH_PATH;
  if (!next.startsWith("/") || next.startsWith("//")) return DEFAULT_POST_AUTH_PATH;
  if (next.includes("://") || next.includes("\\")) return DEFAULT_POST_AUTH_PATH;
  return next;
}

/** Build /login?next=… for the current in-app path + query (e.g. billing?code=). */
export function loginPathWithNext(pathWithQuery: string): string {
  if (!pathWithQuery.startsWith("/") || pathWithQuery.startsWith("//")) return "/login";
  if (pathWithQuery.includes("://") || pathWithQuery.includes("\\")) return "/login";
  return `/login?next=${encodeURIComponent(pathWithQuery)}`;
}

/** Where to send the user after login/signup. Signup without next goes to onboarding. */
export function postAuthDestination(
  next: string | null | undefined,
  mode: "login" | "signup",
): string {
  if (next && safePostAuthPath(next) === next) {
    return next;
  }
  return mode === "signup" ? "/app/onboarding" : DEFAULT_POST_AUTH_PATH;
}

/** Preserve ?next= when switching between /login and /signup. */
export function authAltHref(base: "/login" | "/signup", next: string | null | undefined): string {
  if (!next || safePostAuthPath(next) !== next) return base;
  return `${base}?next=${encodeURIComponent(next)}`;
}

const ONBOARDING_PATH = "/app/onboarding";
const DEFAULT_POST_ONBOARDING_PATH = "/app/onboarding/install";

function isOnboardingPath(path: string): boolean {
  return path === ONBOARDING_PATH || path.startsWith(`${ONBOARDING_PATH}/`) || path.startsWith(`${ONBOARDING_PATH}?`);
}

/**
 * Where to send a signed-in user with no project. Keeps the page they asked for
 * (e.g. /app/settings/billing?code=EARLY50) as ?next= so onboarding can return there.
 */
export function onboardingPathWithNext(pathWithQuery: string | null | undefined): string {
  if (!pathWithQuery || safePostAuthPath(pathWithQuery) !== pathWithQuery) return ONBOARDING_PATH;
  if (isOnboardingPath(pathWithQuery)) return ONBOARDING_PATH;
  return `${ONBOARDING_PATH}?next=${encodeURIComponent(pathWithQuery)}`;
}

/** Where to go after the first project is created: back to ?next= if safe, else widget install. */
export function postOnboardingDestination(next: string | null | undefined): string {
  if (!next || safePostAuthPath(next) !== next) return DEFAULT_POST_ONBOARDING_PATH;
  if (isOnboardingPath(next)) return DEFAULT_POST_ONBOARDING_PATH;
  return next;
}
