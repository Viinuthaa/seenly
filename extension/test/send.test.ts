import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { insertPixel, pixelAttribute } from "../src/pixel";
import { scan } from "../src/scan";
import { installSendInterceptor } from "../src/send";
import type { CreatedEmail, Reply } from "../src/messages";
import { composeHtml, mount } from "./fixtures";

const apiUrl = "https://api.seenly.test";
const pixelUrl = `${apiUrl}/t/AAAAAAAAAAAAAAAAAAAAAA.gif`;

const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

type Harness = {
  calls: { recipient: string; subject: string }[];
  sent: string[];
  stop: () => void;
  respond: (reply: Reply<CreatedEmail>) => void;
};

function setup(html = composeHtml()): Harness {
  mount(html);
  scan(document);

  const calls: Harness["calls"] = [];
  const sent: string[] = [];
  let next: Reply<CreatedEmail> = { ok: true, data: { id: "e1", pixelUrl } };

  document.querySelector(".aoO")!.addEventListener("click", () => {
    sent.push(document.querySelector('[role="textbox"]')!.innerHTML);
  });

  const stop = installSendInterceptor(document, {
    apiUrl,
    createEmail: async (recipient, subject) => {
      calls.push({ recipient, subject });
      return next;
    },
  });
  return { calls, sent, stop, respond: (reply) => (next = reply) };
}

const sendButton = () => document.querySelector<HTMLElement>(".aoO")!;
const toggle = () => document.querySelector<HTMLElement>('[data-seenly="toggle"]')!;
const note = () => document.querySelector<HTMLElement>(".seenly-note");

let harness: Harness | undefined;

beforeEach(() => {
  document.body.innerHTML = "";
});

afterEach(() => {
  harness?.stop();
  harness = undefined;
});

describe("insertPixel", () => {
  it("adds one tiny image and replaces an earlier Seenly pixel", () => {
    mount('<div id="b"><p>Hi</p><img src="https://example.com/logo.png"></div>');
    const body = document.getElementById("b")!;
    insertPixel(body, `${apiUrl}/t/first.gif`, apiUrl);
    insertPixel(body, pixelUrl, apiUrl);

    const pixels = body.querySelectorAll(`img[${pixelAttribute}]`);
    expect(pixels).toHaveLength(1);
    expect((pixels[0] as HTMLImageElement).src).toBe(pixelUrl);
    expect((pixels[0] as HTMLImageElement).width).toBe(1);
    expect(body.querySelectorAll("img")).toHaveLength(2);
  });
});

describe("send interceptor", () => {
  it("lets Send through untouched when tracking is off, and strips a leftover pixel", async () => {
    harness = setup();
    const body = document.querySelector('[role="textbox"]')!;
    insertPixel(body as HTMLElement, pixelUrl, apiUrl);

    sendButton().click();
    await flush();

    expect(harness.calls).toHaveLength(0);
    expect(harness.sent).toHaveLength(1);
    expect(harness.sent[0]).not.toContain("/t/");
  });

  it("holds Send, creates the tracked email, adds the pixel, then sends once", async () => {
    harness = setup(composeHtml({ to: ["dana@brightfield.co", "lee@example.com"], subject: "Q1 plan" }));
    toggle().click();

    sendButton().click();
    expect(harness.sent).toHaveLength(0);
    await flush();

    expect(harness.calls).toEqual([{ recipient: "dana@brightfield.co, lee@example.com", subject: "Q1 plan" }]);
    expect(harness.sent).toHaveLength(1);
    expect(harness.sent[0]).toContain(`src="${pixelUrl}"`);
  });

  it("creates only one tracked email when Send is clicked twice quickly", async () => {
    harness = setup();
    toggle().click();

    sendButton().click();
    sendButton().click();
    await flush();

    expect(harness.calls).toHaveLength(1);
    expect(harness.sent).toHaveLength(1);
  });

  it("handles Ctrl+Enter from the message body", async () => {
    harness = setup();
    toggle().click();

    const bodyEl = document.querySelector('[role="textbox"]')!;
    bodyEl.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true, bubbles: true, cancelable: true }));
    await flush();

    expect(harness.calls).toHaveLength(1);
    expect(harness.sent).toHaveLength(1);
    expect(harness.sent[0]).toContain("/t/");
  });

  it("handles Cmd+Enter as well", async () => {
    harness = setup();
    toggle().click();

    document
      .querySelector('[role="textbox"]')!
      .dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", metaKey: true, bubbles: true, cancelable: true }));
    await flush();

    expect(harness.sent).toHaveLength(1);
  });

  it("does not react to Enter without a modifier", async () => {
    harness = setup();
    toggle().click();
    document
      .querySelector('[role="textbox"]')!
      .dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    await flush();
    expect(harness.calls).toHaveLength(0);
  });

  it("uses a placeholder recipient when none can be read", async () => {
    harness = setup(composeHtml({ to: [] }));
    toggle().click();
    sendButton().click();
    await flush();
    expect(harness.calls[0]?.recipient).toBe("Unknown recipient");
  });

  it("does not send when tracking fails, and the next Send goes out untracked", async () => {
    harness = setup();
    toggle().click();
    harness.respond({ ok: false, error: "Sign in", code: "signed_out" });

    sendButton().click();
    await flush();

    expect(harness.sent).toHaveLength(0);
    expect(note()?.hidden).toBe(false);
    expect(note()?.textContent).toMatch(/Sign in from the Seenly toolbar icon/);

    sendButton().click();
    await flush();

    expect(harness.calls).toHaveLength(1);
    expect(harness.sent).toHaveLength(1);
    expect(harness.sent[0]).not.toContain("/t/");
    expect(note()?.hidden).toBe(true);
  });

  it("shows a different message for server failures", async () => {
    harness = setup();
    toggle().click();
    harness.respond({ ok: false, error: "down", code: "network" });
    sendButton().click();
    await flush();
    expect(note()?.textContent).toMatch(/could not track this email/);
  });

  it("clears the busy state after a failure", async () => {
    harness = setup();
    toggle().click();
    harness.respond({ ok: false, error: "down", code: "server" });
    sendButton().click();
    await flush();
    expect(toggle().hasAttribute("aria-busy")).toBe(false);
  });
});
