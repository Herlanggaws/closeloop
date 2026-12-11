export const CAPTURE_TIMEOUT_MS = 10_000;
export const CONFIG_FETCH_TIMEOUT_MS = 4_000;
export const SCREENSHOT_UNAVAILABLE_COPY =
  "Screenshot unavailable — we will send your report without one.";
export const SCREENSHOT_NOT_CAPTURED_REASON = "not_captured";

const MASK_BLUR_FILTER = "blur(8px)";

export class CaptureTimeoutError extends Error {
  constructor(timeoutMs: number) {
    super(`capture timed out after ${timeoutMs}ms`);
    this.name = "CaptureTimeoutError";
  }
}

/**
 * Rejects with CaptureTimeoutError once `timeoutMs` elapses and aborts the signal handed to
 * `run`, so work that is still pending (e.g. a hung render) can release what it holds.
 * A result that arrives after the timeout is dropped.
 */
export function withTimeout<T>(
  run: (signal: AbortSignal) => Promise<T>,
  timeoutMs: number,
): Promise<T> {
  const controller = new AbortController();
  return new Promise<T>((resolve, reject) => {
    const timer = setTimeout(() => {
      controller.abort();
      reject(new CaptureTimeoutError(timeoutMs));
    }, timeoutMs);

    Promise.resolve()
      .then(() => run(controller.signal))
      .then(resolve, reject)
      .finally(() => clearTimeout(timer));
  });
}

export function describeCaptureFailure(error: unknown): string {
  if (error instanceof CaptureTimeoutError) return "timeout";
  if (error instanceof Error && error.message) return error.message;
  return "unknown error";
}

type StyledNode = { style: { filter: string } };

/**
 * Blurs the nodes while `task` runs. Filters are restored when the task settles or when the
 * signal aborts, whichever comes first: a render that hangs never settles, and the page
 * must not stay blurred.
 */
export async function withBlurredNodes<T>(
  nodes: StyledNode[],
  signal: AbortSignal,
  task: () => Promise<T>,
): Promise<T> {
  const previousFilters = nodes.map((node) => node.style.filter);
  let isRestored = false;
  const restore = () => {
    if (isRestored) return;
    isRestored = true;
    nodes.forEach((node, index) => {
      node.style.filter = previousFilters[index];
    });
  };

  nodes.forEach((node) => {
    node.style.filter = MASK_BLUR_FILTER;
  });
  signal.addEventListener("abort", restore, { once: true });
  try {
    return await task();
  } finally {
    signal.removeEventListener("abort", restore);
    restore();
  }
}

/** `<video>` clones await media loading with no timeout, which hangs in iOS in-app webviews. */
export function isVideoNode(node: Node): boolean {
  return (node as Element).tagName === "VIDEO";
}
