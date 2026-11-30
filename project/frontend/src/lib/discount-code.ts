const DISCOUNT_CODE_RE = /^[A-Za-z0-9]{1,32}$/;

/** Validates a `?code=` query value for checkout prefill. Rejects empty, overlong, or non-alphanumeric. */
export function parseDiscountCodeParam(raw: string | null | undefined): string | null {
  if (raw == null) return null;
  const code = raw.trim();
  if (!DISCOUNT_CODE_RE.test(code)) return null;
  return code;
}

/** Early-access badge is only for Indie monthly checkout (the EARLY50 product). */
export function showEarlyAccessCheckoutBadge(
  code: string | null | undefined,
  interval: "month" | "year",
): boolean {
  return Boolean(code) && interval === "month";
}
