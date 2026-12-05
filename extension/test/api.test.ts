import { describe, expect, it } from "vitest";
import { ApiError, createApi } from "../src/api";
import type { Session, SessionStore } from "../src/session";

function memoryStore(initial: Session | null): SessionStore & { current: Session | null } {
  const store = {
    current: initial,
    async get() {
      return store.current;
    },
    async set(s: Session) {
      store.current = s;
    },
    async clear() {
      store.current = null;
    },
  };
  return store;
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

type Call = { url: string; init: RequestInit };

function setup(responder: (call: Call) => Response | Promise<Response>, session: Session | null = { token: "tok", email: "me@example.com" }) {
  const calls: Call[] = [];
  const store = memoryStore(session);
  const fetchFn = (async (url: string, init: RequestInit) => {
    const call = { url, init };
    calls.push(call);
    return responder(call);
  }) as unknown as typeof fetch;
  return { api: createApi({ baseUrl: "https://api.seenly.test", fetchFn, store }), calls, store };
}

describe("createApi", () => {
  it("logs in without an Authorization header", async () => {
    const { api, calls } = setup(() => jsonResponse(200, { session_token: "s1", email: "me@example.com" }), null);
    await expect(api.login("google-id-token")).resolves.toEqual({ token: "s1", email: "me@example.com" });
    const headers = new Headers(calls[0]?.init.headers);
    expect(headers.get("Authorization")).toBeNull();
    expect(JSON.parse(String(calls[0]?.init.body))).toEqual({ id_token: "google-id-token" });
  });

  it("creates an email with the bearer token and maps the response", async () => {
    const { api, calls } = setup(() => jsonResponse(201, { id: "e1", pixel_url: "https://api.seenly.test/t/abc.gif" }));
    await expect(api.createEmail("dana@example.com", "Hello")).resolves.toEqual({
      id: "e1",
      pixelUrl: "https://api.seenly.test/t/abc.gif",
    });
    const headers = new Headers(calls[0]?.init.headers);
    expect(headers.get("Authorization")).toBe("Bearer tok");
    expect(calls[0]?.url).toBe("https://api.seenly.test/v1/emails");
    expect(JSON.parse(String(calls[0]?.init.body))).toEqual({ recipient: "dana@example.com", subject: "Hello" });
  });

  it("refuses to call the server when signed out", async () => {
    const { api, calls } = setup(() => jsonResponse(200, {}), null);
    await expect(api.createEmail("a@b.com", "x")).rejects.toMatchObject({ code: "signed_out" });
    expect(calls).toHaveLength(0);
  });

  it("clears the session when the server rejects it", async () => {
    const { api, store } = setup(() => jsonResponse(401, { error: "Your session has expired." }));
    await expect(api.listEmails()).rejects.toMatchObject({ code: "signed_out" });
    expect(store.current).toBeNull();
  });

  it("reports network failures", async () => {
    const { api } = setup(() => {
      throw new TypeError("Failed to fetch");
    });
    await expect(api.createEmail("a@b.com", "x")).rejects.toMatchObject({ code: "network" });
  });

  it("passes through server error messages", async () => {
    const { api } = setup(() => jsonResponse(400, { error: "recipient is required." }));
    const error = await api.createEmail("", "x").catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ code: "server", message: "recipient is required." });
  });

  it("falls back to a plain message when the error body is not JSON", async () => {
    const { api } = setup(() => new Response("bad gateway", { status: 502 }));
    await expect(api.listEmails()).rejects.toMatchObject({ code: "server", message: "Seenly ran into a problem. Try again." });
  });

  it("maps the email list and opens to camel case", async () => {
    const emails = {
      emails: [
        {
          id: "e1",
          recipient: "dana@example.com",
          subject: "Hello",
          tracking_enabled: true,
          sent_at: "2026-12-01T09:00:00Z",
          open_count: 3,
          human_open_count: 2,
          automatic_open_count: 1,
          last_human_opened_at: "2026-12-01T09:14:00Z",
        },
      ],
    };
    const opens = {
      opens: [{ opened_at: "2026-12-01T09:14:00Z", classification: "human", confidence: 85, seconds_since_send: 840 }],
    };
    const { api, calls } = setup(({ url }) => jsonResponse(200, url.includes("/opens") ? opens : emails));

    const list = await api.listEmails();
    expect(list[0]).toMatchObject({ id: "e1", humanOpenCount: 2, automaticOpenCount: 1, lastHumanOpenedAt: "2026-12-01T09:14:00Z" });
    expect(calls[0]?.url).toContain("limit=50");

    await expect(api.listOpens("e1")).resolves.toEqual([
      { openedAt: "2026-12-01T09:14:00Z", classification: "human", confidence: 85, secondsSinceSend: 840 },
    ]);
  });
});
