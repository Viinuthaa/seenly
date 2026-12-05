import { describe, expect, it } from "vitest";
import { AuthError, buildAuthUrl, readRedirect, signInWithGoogle, tokenNonce } from "../src/auth";

function idToken(payload: Record<string, unknown>): string {
  const encode = (v: unknown) => btoa(JSON.stringify(v)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  return `${encode({ alg: "RS256" })}.${encode(payload)}.signature`;
}

const redirectUri = "https://abcdef.chromiumapp.org/";

describe("buildAuthUrl", () => {
  it("asks Google for an ID token with the nonce and email scope", () => {
    const url = new URL(buildAuthUrl({ clientId: "client-1", redirectUri, nonce: "n-1" }));
    expect(url.origin + url.pathname).toBe("https://accounts.google.com/o/oauth2/v2/auth");
    expect(url.searchParams.get("response_type")).toBe("id_token");
    expect(url.searchParams.get("client_id")).toBe("client-1");
    expect(url.searchParams.get("redirect_uri")).toBe(redirectUri);
    expect(url.searchParams.get("scope")).toBe("openid email");
    expect(url.searchParams.get("nonce")).toBe("n-1");
  });
});

describe("readRedirect", () => {
  it("reads the ID token from the fragment", () => {
    expect(readRedirect(`${redirectUri}#id_token=abc.def.ghi&state=x`).idToken).toBe("abc.def.ghi");
  });

  it("reports errors from Google", () => {
    expect(() => readRedirect(`${redirectUri}#error=access_denied`)).toThrow(/access_denied/);
  });

  it("rejects a redirect without a token", () => {
    expect(() => readRedirect(`${redirectUri}#state=x`)).toThrow(AuthError);
  });
});

describe("tokenNonce", () => {
  it("returns the nonce claim", () => {
    expect(tokenNonce(idToken({ nonce: "n-1" }))).toBe("n-1");
  });

  it("returns null for malformed tokens", () => {
    expect(tokenNonce("nonsense")).toBeNull();
    expect(tokenNonce("a.!!!.c")).toBeNull();
    expect(tokenNonce(idToken({ sub: "1" }))).toBeNull();
  });
});

describe("signInWithGoogle", () => {
  const base = { clientId: "client-1", redirectUri, nonce: "n-1" };

  it("returns the ID token when the nonce matches", async () => {
    const token = idToken({ nonce: "n-1" });
    const launch = async () => `${redirectUri}#id_token=${token}`;
    await expect(signInWithGoogle({ ...base, launch })).resolves.toBe(token);
  });

  it("rejects a token issued for a different nonce", async () => {
    const launch = async () => `${redirectUri}#id_token=${idToken({ nonce: "other" })}`;
    await expect(signInWithGoogle({ ...base, launch })).rejects.toThrow(/could not be verified/);
  });

  it("rejects when the user closes the window", async () => {
    await expect(signInWithGoogle({ ...base, launch: async () => undefined })).rejects.toThrow(/cancelled/);
  });

  it("fails clearly when no client ID is configured", async () => {
    await expect(signInWithGoogle({ ...base, clientId: "", launch: async () => "" })).rejects.toThrow(/client ID/);
  });
});
