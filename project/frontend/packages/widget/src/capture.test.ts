import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  CaptureTimeoutError,
  describeCaptureFailure,
  isVideoNode,
  withBlurredNodes,
  withTimeout,
} from "./capture";

const neverSettles = () => new Promise<never>(() => undefined);
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

describe("withTimeout", () => {
  it("resolves with the task result when it finishes in time", async () => {
    const result = await withTimeout(async () => "shot", 50);
    assert.equal(result, "shot");
  });

  it("propagates task errors unchanged", async () => {
    await assert.rejects(
      withTimeout(async () => {
        throw new Error("render failed");
      }, 50),
      /render failed/,
    );
  });

  it("rejects with CaptureTimeoutError and aborts the signal when the task hangs", async () => {
    let seenSignal: AbortSignal | undefined;
    await assert.rejects(
      withTimeout((signal) => {
        seenSignal = signal;
        return neverSettles();
      }, 20),
      CaptureTimeoutError,
    );
    assert.equal(seenSignal?.aborted, true);
  });

  it("ignores a result that arrives after the timeout", async () => {
    const late = withTimeout(async () => {
      await wait(40);
      return "late shot";
    }, 10);
    await assert.rejects(late, CaptureTimeoutError);
    await wait(60);
  });

  it("does not abort the signal when the task settles in time", async () => {
    let seenSignal: AbortSignal | undefined;
    await withTimeout(async (signal) => {
      seenSignal = signal;
      return 1;
    }, 50);
    assert.equal(seenSignal?.aborted, false);
  });
});

describe("describeCaptureFailure", () => {
  it("labels timeouts as timeout", () => {
    assert.equal(describeCaptureFailure(new CaptureTimeoutError(10_000)), "timeout");
  });

  it("uses the error message otherwise", () => {
    assert.equal(describeCaptureFailure(new Error("tainted canvas")), "tainted canvas");
  });

  it("falls back for non-error values", () => {
    assert.equal(describeCaptureFailure(undefined), "unknown error");
  });
});

describe("withBlurredNodes", () => {
  const makeNodes = () => [{ style: { filter: "" } }, { style: { filter: "grayscale(1)" } }];

  it("blurs while the task runs and restores previous filters afterwards", async () => {
    const nodes = makeNodes();
    const duringTask = await withBlurredNodes(nodes, new AbortController().signal, async () =>
      nodes.map((node) => node.style.filter),
    );
    assert.deepEqual(duringTask, ["blur(8px)", "blur(8px)"]);
    assert.deepEqual(
      nodes.map((node) => node.style.filter),
      ["", "grayscale(1)"],
    );
  });

  it("restores filters when the task throws", async () => {
    const nodes = makeNodes();
    await assert.rejects(
      withBlurredNodes(nodes, new AbortController().signal, async () => {
        throw new Error("boom");
      }),
      /boom/,
    );
    assert.deepEqual(
      nodes.map((node) => node.style.filter),
      ["", "grayscale(1)"],
    );
  });

  it("restores filters when the capture times out even though the render never settles", async () => {
    const nodes = makeNodes();
    await assert.rejects(
      withTimeout((signal) => withBlurredNodes(nodes, signal, neverSettles), 20),
      CaptureTimeoutError,
    );
    assert.deepEqual(
      nodes.map((node) => node.style.filter),
      ["", "grayscale(1)"],
    );
  });
});

describe("isVideoNode", () => {
  it("matches video elements only", () => {
    assert.equal(isVideoNode({ tagName: "VIDEO" } as unknown as Node), true);
    assert.equal(isVideoNode({ tagName: "DIV" } as unknown as Node), false);
    assert.equal(isVideoNode({ nodeType: 3 } as unknown as Node), false);
  });
});
