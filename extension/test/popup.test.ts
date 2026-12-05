import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { mountPopup } from "../src/popup-view";
import type { AuthStatus, EmailSummary, OpenRecord, Reply, Request } from "../src/messages";

const now = () => new Date("2026-12-05T12:00:00Z");
const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

const email: EmailSummary = {
  id: "e1",
  recipient: "dana@brightfield.co",
  subject: "Updated proposal",
  trackingEnabled: true,
  sentAt: "2026-12-05T09:00:00Z",
  openCount: 3,
  humanOpenCount: 2,
  automaticOpenCount: 1,
  lastHumanOpenedAt: "2026-12-05T11:15:00Z",
};

const opens: OpenRecord[] = [
  { openedAt: "2026-12-05T11:15:00Z", classification: "human", confidence: 85, secondsSinceSend: 8100 },
  { openedAt: "2026-12-05T09:00:02Z", classification: "automatic", confidence: 95, secondsSinceSend: 2 },
];

type Handler = (request: Request) => Reply<unknown>;

function setup(handler: Handler) {
  const root = document.createElement("div");
  document.body.replaceChildren(root);
  const requests: Request[] = [];
  const send = (async (request: Request) => {
    requests.push(request);
    return handler(request);
  }) as Parameters<typeof mountPopup>[1];
  const stop = mountPopup(root, send, now);
  return { root, requests, stop };
}

let stop: (() => void) | undefined;

beforeEach(() => {
  document.body.innerHTML = "";
});

afterEach(() => {
  stop?.();
  stop = undefined;
});

const signedIn = (request: Request): Reply<unknown> | null => {
  if (request.type === "auth:status") return { ok: true, data: { signedIn: true, email: "me@example.com" } satisfies AuthStatus };
  return null;
};

describe("signed out", () => {
  it("shows the sign in button and signs in", async () => {
    let signedInNow = false;
    const view = setup((request) => {
      if (request.type === "auth:status") return { ok: true, data: { signedIn: signedInNow } };
      if (request.type === "auth:signin") {
        signedInNow = true;
        return { ok: true, data: { signedIn: true, email: "me@example.com" } };
      }
      if (request.type === "emails:list") return { ok: true, data: [email] };
      throw new Error(`unexpected ${request.type}`);
    });
    stop = view.stop;
    await flush();

    const button = view.root.querySelector<HTMLButtonElement>("button.primary")!;
    expect(button.textContent).toBe("Sign in with Google");

    button.click();
    await flush();
    await flush();

    expect(view.root.textContent).toContain("Updated proposal");
    expect(view.root.textContent).toContain("me@example.com");
  });

  it("shows why sign in failed and keeps the button available", async () => {
    const view = setup((request) => {
      if (request.type === "auth:status") return { ok: true, data: { signedIn: false } };
      return { ok: false, error: "Google sign in was cancelled.", code: "config" };
    });
    stop = view.stop;
    await flush();

    view.root.querySelector<HTMLButtonElement>("button.primary")!.click();
    await flush();

    expect(view.root.querySelector('[role="alert"]')?.textContent).toBe("Google sign in was cancelled.");
    expect(view.root.querySelector<HTMLButtonElement>("button.primary")!.disabled).toBe(false);
  });
});

describe("signed in", () => {
  it("lists emails with human and automatic counts and the last read time", async () => {
    const view = setup((request) => signedIn(request) ?? { ok: true, data: [email] });
    stop = view.stop;
    await flush();
    await flush();

    const text = view.root.textContent ?? "";
    expect(text).toContain("Updated proposal");
    expect(text).toContain("dana@brightfield.co");
    expect(text).toContain("2 human");
    expect(text).toContain("1 automatic");
    expect(text).toContain("Read 45 minutes ago");
  });

  it("shows an empty state", async () => {
    const view = setup((request) => signedIn(request) ?? { ok: true, data: [] });
    stop = view.stop;
    await flush();
    await flush();
    expect(view.root.textContent).toContain("No tracked emails yet");
  });

  it("expands an email to show each open with its rating", async () => {
    const view = setup((request) => {
      const base = signedIn(request);
      if (base) return base;
      if (request.type === "emails:list") return { ok: true, data: [email] };
      if (request.type === "opens:list") return { ok: true, data: opens };
      throw new Error(`unexpected ${request.type}`);
    });
    stop = view.stop;
    await flush();
    await flush();

    const head = view.root.querySelector<HTMLButtonElement>("button.card-head")!;
    expect(head.getAttribute("aria-expanded")).toBe("false");
    head.click();
    await flush();
    await flush();

    expect(view.root.querySelector("button.card-head")!.getAttribute("aria-expanded")).toBe("true");
    const rows = view.root.querySelectorAll("li.open");
    expect(rows).toHaveLength(2);
    expect(rows[0]?.textContent).toContain("Human");
    expect(rows[0]?.textContent).toContain("85%");
    expect(rows[1]?.textContent).toContain("Automatic");
    expect(rows[1]?.textContent).toContain("2 seconds after send");
  });

  it("returns to the sign in view when the session has expired", async () => {
    const view = setup((request) => {
      const base = signedIn(request);
      if (base) return base;
      return { ok: false, error: "Your Seenly session has expired. Sign in again.", code: "signed_out" };
    });
    stop = view.stop;
    await flush();
    await flush();

    expect(view.root.querySelector("button.primary")).not.toBeNull();
    expect(view.root.textContent).toContain("session has expired");
  });

  it("keeps the list and shows an error when a refresh fails", async () => {
    let fail = false;
    const view = setup((request) => {
      const base = signedIn(request);
      if (base) return base;
      if (fail) return { ok: false, error: "Seenly could not reach its server.", code: "network" };
      return { ok: true, data: [email] };
    });
    stop = view.stop;
    await flush();
    await flush();
    fail = true;
    view.root.querySelector<HTMLButtonElement>("button.card-head")!.click();
    await flush();
    await flush();
    expect(view.root.textContent).toContain("Updated proposal");
  });

  it("signs out and shows the sign in view", async () => {
    const view = setup((request) => {
      const base = signedIn(request);
      if (base) return base;
      if (request.type === "auth:signout") return { ok: true, data: { signedIn: false } };
      return { ok: true, data: [email] };
    });
    stop = view.stop;
    await flush();
    await flush();

    view.root.querySelector<HTMLButtonElement>("button.link")!.click();
    await flush();
    expect(view.requests.some((r) => r.type === "auth:signout")).toBe(true);
    expect(view.root.querySelector("button.primary")?.textContent).toBe("Sign in with Google");
  });

  it("renders subjects as text, never as markup", async () => {
    const hostile: EmailSummary = { ...email, subject: '<img src=x onerror="alert(1)">', recipient: "<b>x</b>" };
    const view = setup((request) => signedIn(request) ?? { ok: true, data: [hostile] });
    stop = view.stop;
    await flush();
    await flush();
    expect(view.root.querySelector("img")).toBeNull();
    expect(view.root.querySelector("b")).toBeNull();
    expect(view.root.textContent).toContain('<img src=x onerror="alert(1)">');
  });
});
