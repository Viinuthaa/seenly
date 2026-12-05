const authEndpoint = "https://accounts.google.com/o/oauth2/v2/auth";

export class AuthError extends Error {}

export function buildAuthUrl(params: { clientId: string; redirectUri: string; nonce: string }): string {
  const url = new URL(authEndpoint);
  url.searchParams.set("client_id", params.clientId);
  url.searchParams.set("response_type", "id_token");
  url.searchParams.set("redirect_uri", params.redirectUri);
  url.searchParams.set("scope", "openid email");
  url.searchParams.set("nonce", params.nonce);
  url.searchParams.set("prompt", "select_account");
  return url.toString();
}

export function readRedirect(redirectUrl: string): { idToken: string } {
  const fragment = new URL(redirectUrl).hash.replace(/^#/, "");
  const params = new URLSearchParams(fragment);
  const error = params.get("error");
  if (error) throw new AuthError(`Google sign in failed: ${error}`);
  const idToken = params.get("id_token");
  if (!idToken) throw new AuthError("Google did not return an ID token.");
  return { idToken };
}

export function tokenNonce(idToken: string): string | null {
  const payload = idToken.split(".")[1];
  if (!payload) return null;
  try {
    const padded = payload.replace(/-/g, "+").replace(/_/g, "/");
    const json = JSON.parse(atob(padded)) as { nonce?: unknown };
    return typeof json.nonce === "string" ? json.nonce : null;
  } catch {
    return null;
  }
}

type SignInDeps = {
  clientId: string;
  redirectUri: string;
  nonce: string;
  launch: (url: string) => Promise<string | undefined>;
};

export async function signInWithGoogle(deps: SignInDeps): Promise<string> {
  if (!deps.clientId) throw new AuthError("The Google client ID is not set in this build of Seenly.");
  const url = buildAuthUrl({ clientId: deps.clientId, redirectUri: deps.redirectUri, nonce: deps.nonce });
  const redirect = await deps.launch(url);
  if (!redirect) throw new AuthError("Google sign in was cancelled.");
  const { idToken } = readRedirect(redirect);
  if (tokenNonce(idToken) !== deps.nonce) throw new AuthError("Google sign in could not be verified.");
  return idToken;
}
