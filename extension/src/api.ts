import type { CreatedEmail, EmailSummary, ErrorCode, OpenRecord } from "./messages";
import type { SessionStore } from "./session";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: ErrorCode,
  ) {
    super(message);
  }
}

type Deps = {
  baseUrl: string;
  fetchFn: typeof fetch;
  store: SessionStore;
};

type ServerEmail = {
  id: string;
  recipient: string;
  subject: string;
  tracking_enabled: boolean;
  sent_at: string;
  open_count: number;
  human_open_count: number;
  automatic_open_count: number;
  last_human_opened_at: string | null;
};

type ServerOpen = {
  opened_at: string;
  classification: OpenRecord["classification"];
  confidence: number;
  seconds_since_send: number;
};

export function createApi({ baseUrl, fetchFn, store }: Deps) {
  async function request<T>(path: string, init: RequestInit = {}, authenticated = true): Promise<T> {
    const headers = new Headers(init.headers);
    if (init.body) headers.set("Content-Type", "application/json");

    if (authenticated) {
      const session = await store.get();
      if (!session) throw new ApiError("Sign in to Seenly to track emails.", "signed_out");
      headers.set("Authorization", `Bearer ${session.token}`);
    }

    let response: Response;
    try {
      response = await fetchFn(`${baseUrl}${path}`, { ...init, headers });
    } catch {
      throw new ApiError("Seenly could not reach its server.", "network");
    }

    if (response.status === 401 && authenticated) {
      await store.clear();
      throw new ApiError("Your Seenly session has expired. Sign in again.", "signed_out");
    }
    if (!response.ok) {
      let message = "Seenly ran into a problem. Try again.";
      try {
        const body = (await response.json()) as { error?: string };
        if (body.error) message = body.error;
      } catch {
        message = "Seenly ran into a problem. Try again.";
      }
      throw new ApiError(message, "server");
    }
    return (await response.json()) as T;
  }

  return {
    async login(idToken: string): Promise<{ token: string; email: string }> {
      const body = await request<{ session_token: string; email: string }>(
        "/v1/auth/google",
        { method: "POST", body: JSON.stringify({ id_token: idToken }) },
        false,
      );
      return { token: body.session_token, email: body.email };
    },

    async createEmail(recipient: string, subject: string): Promise<CreatedEmail> {
      const body = await request<{ id: string; pixel_url: string }>("/v1/emails", {
        method: "POST",
        body: JSON.stringify({ recipient, subject }),
      });
      return { id: body.id, pixelUrl: body.pixel_url };
    },

    async listEmails(): Promise<EmailSummary[]> {
      const body = await request<{ emails: ServerEmail[] }>("/v1/emails?limit=50");
      return body.emails.map((e) => ({
        id: e.id,
        recipient: e.recipient,
        subject: e.subject,
        trackingEnabled: e.tracking_enabled,
        sentAt: e.sent_at,
        openCount: e.open_count,
        humanOpenCount: e.human_open_count,
        automaticOpenCount: e.automatic_open_count,
        lastHumanOpenedAt: e.last_human_opened_at,
      }));
    },

    async listOpens(emailId: string): Promise<OpenRecord[]> {
      const body = await request<{ opens: ServerOpen[] }>(`/v1/emails/${encodeURIComponent(emailId)}/opens`);
      return body.opens.map((o) => ({
        openedAt: o.opened_at,
        classification: o.classification,
        confidence: o.confidence,
        secondsSinceSend: o.seconds_since_send,
      }));
    },
  };
}

export type Api = ReturnType<typeof createApi>;
