export type AuthStatus = { signedIn: boolean; email?: string };

export type CreatedEmail = { id: string; pixelUrl: string };

export type EmailSummary = {
  id: string;
  recipient: string;
  subject: string;
  trackingEnabled: boolean;
  sentAt: string;
  openCount: number;
  humanOpenCount: number;
  automaticOpenCount: number;
  lastHumanOpenedAt: string | null;
};

export type OpenRecord = {
  openedAt: string;
  classification: "human" | "automatic" | "unknown";
  confidence: number;
  secondsSinceSend: number;
};

export type ErrorCode = "signed_out" | "network" | "server" | "config";

export type Request =
  | { type: "auth:status" }
  | { type: "auth:signin" }
  | { type: "auth:signout" }
  | { type: "email:create"; recipient: string; subject: string }
  | { type: "emails:list" }
  | { type: "opens:list"; emailId: string };

export type Reply<T> = { ok: true; data: T } | { ok: false; error: string; code: ErrorCode };

export function send<T>(request: Request): Promise<Reply<T>> {
  return chrome.runtime.sendMessage(request) as Promise<Reply<T>>;
}
