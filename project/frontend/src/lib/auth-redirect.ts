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
