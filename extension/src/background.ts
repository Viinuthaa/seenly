import { ApiError, createApi } from "./api";
import { AuthError, signInWithGoogle } from "./auth";
import { apiUrl, googleClientId } from "./config";
import type { ErrorCode, Reply, Request } from "./messages";
import { chromeSessionStore } from "./session";

const api = createApi({ baseUrl: apiUrl, fetchFn: fetch.bind(globalThis), store: chromeSessionStore });

async function handle(request: Request): Promise<unknown> {
  switch (request.type) {
    case "auth:status": {
      const session = await chromeSessionStore.get();
      return { signedIn: session !== null, email: session?.email };
    }
    case "auth:signin": {
      const idToken = await signInWithGoogle({
        clientId: googleClientId,
        redirectUri: chrome.identity.getRedirectURL(),
        nonce: crypto.randomUUID(),
        launch: (url) => chrome.identity.launchWebAuthFlow({ url, interactive: true }),
      });
      const session = await api.login(idToken);
      await chromeSessionStore.set(session);
      return { signedIn: true, email: session.email };
    }
    case "auth:signout":
      await chromeSessionStore.clear();
      return { signedIn: false };
    case "email:create":
      return api.createEmail(request.recipient, request.subject);
    case "emails:list":
      return api.listEmails();
    case "opens:list":
      return api.listOpens(request.emailId);
  }
}

function toReply(error: unknown): Reply<never> {
  if (error instanceof ApiError) return { ok: false, error: error.message, code: error.code };
  if (error instanceof AuthError) return { ok: false, error: error.message, code: "config" satisfies ErrorCode };
  return { ok: false, error: "Seenly ran into a problem. Try again.", code: "server" };
}

chrome.runtime.onMessage.addListener((request: Request, sender, sendResponse) => {
  if (sender.id !== chrome.runtime.id) return false;
  handle(request)
    .then((data) => sendResponse({ ok: true, data }))
    .catch((error) => sendResponse(toReply(error)));
  return true;
});
