import { describe, expect, it } from "vitest";
import { afterSend, classLabel, readStatus, relativeTime } from "../src/format";
import type { EmailSummary } from "../src/messages";

const now = new Date("2026-12-05T12:00:00Z");

function email(overrides: Partial<EmailSummary>): EmailSummary {
  return {
    id: "e1",
    recipient: "dana@example.com",
    subject: "Hello",
    trackingEnabled: true,
    sentAt: "2026-12-05T09:00:00Z",
    openCount: 0,
    humanOpenCount: 0,
    automaticOpenCount: 0,
    lastHumanOpenedAt: null,
    ...overrides,
  };
}

describe("relativeTime", () => {
  it("describes recent and older times", () => {
    expect(relativeTime("2026-12-05T11:59:40Z", now)).toBe("just now");
    expect(relativeTime("2026-12-05T11:59:00Z", now)).toBe("1 minute ago");
    expect(relativeTime("2026-12-05T11:15:00Z", now)).toBe("45 minutes ago");
    expect(relativeTime("2026-12-05T10:00:00Z", now)).toBe("2 hours ago");
    expect(relativeTime("2026-12-03T12:00:00Z", now)).toBe("2 days ago");
  });

  it("falls back to a date after a week and to empty for bad input", () => {
    expect(relativeTime("2026-11-01T12:00:00Z", now)).toMatch(/Nov/);
    expect(relativeTime("not a date", now)).toBe("");
  });
});

describe("readStatus", () => {
  it("prefers the last human open", () => {
    const status = readStatus(email({ humanOpenCount: 1, automaticOpenCount: 2, lastHumanOpenedAt: "2026-12-05T11:15:00Z" }), now);
    expect(status).toBe("Read 45 minutes ago");
  });

  it("says when only automatic opens exist", () => {
    expect(readStatus(email({ automaticOpenCount: 1 }), now)).toBe("Only automatic opens so far");
  });

  it("says when nothing has opened it", () => {
    expect(readStatus(email({}), now)).toBe("Not opened yet");
  });
});

describe("labels", () => {
  it("names each classification", () => {
    expect(classLabel("human")).toBe("Human");
    expect(classLabel("automatic")).toBe("Automatic");
    expect(classLabel("unknown")).toBe("Unknown");
  });

  it("describes the delay after sending", () => {
    expect(afterSend(1)).toBe("1 second after send");
    expect(afterSend(45)).toBe("45 seconds after send");
    expect(afterSend(720)).toBe("12 minutes after send");
    expect(afterSend(7200)).toBe("2 hours after send");
    expect(afterSend(172_800)).toBe("2 days after send");
  });
});
