import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { githubIssueFromEvents } from "./github-issue.ts";
import type { TicketEvent } from "./tickets.ts";

function ev(kind: string, payload: TicketEvent["payload"], createdAt: string): TicketEvent {
  return {
    id: createdAt,
    ticket_id: "t1",
    actor: "system",
    kind,
    payload,
    created_at: createdAt,
  };
}

describe("githubIssueFromEvents", () => {
  it("returns empty when there are no events", () => {
    assert.deepEqual(githubIssueFromEvents(undefined), { url: "", number: null });
    assert.deepEqual(githubIssueFromEvents([]), { url: "", number: null });
  });

  it("reads object payload", () => {
    const events = [
      ev("github_issue_created", { html_url: "https://github.com/o/r/issues/42", number: 42 }, "2"),
    ];
    assert.deepEqual(githubIssueFromEvents(events), {
      url: "https://github.com/o/r/issues/42",
      number: 42,
    });
  });

  it("reads string payload", () => {
    const events = [
      ev(
        "github_issue_created",
        JSON.stringify({ html_url: "https://github.com/o/r/issues/7", number: 7 }),
        "2",
      ),
    ];
    assert.deepEqual(githubIssueFromEvents(events), {
      url: "https://github.com/o/r/issues/7",
      number: 7,
    });
  });

  it("returns empty on invalid JSON string payload", () => {
    const events = [ev("github_issue_created", "{not json", "2")];
    assert.deepEqual(githubIssueFromEvents(events), { url: "", number: null });
  });

  it("uses the latest github_issue_created event", () => {
    const events = [
      ev("github_issue_created", { html_url: "https://github.com/o/r/issues/1", number: 1 }, "1"),
      ev("note_added", { body: "x" }, "2"),
      ev("github_issue_created", { html_url: "https://github.com/o/r/issues/2", number: 2 }, "3"),
    ];
    assert.deepEqual(githubIssueFromEvents(events), {
      url: "https://github.com/o/r/issues/2",
      number: 2,
    });
  });
});