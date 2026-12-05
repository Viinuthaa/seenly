export type Session = { token: string; email: string };

export interface SessionStore {
  get(): Promise<Session | null>;
  set(session: Session): Promise<void>;
  clear(): Promise<void>;
}

const key = "session";

export const chromeSessionStore: SessionStore = {
  async get() {
    const stored = await chrome.storage.local.get(key);
    const value = stored[key] as Session | undefined;
    if (!value || typeof value.token !== "string" || typeof value.email !== "string") return null;
    return value;
  },
  async set(session) {
    await chrome.storage.local.set({ [key]: session });
  },
  async clear() {
    await chrome.storage.local.remove(key);
  },
};
