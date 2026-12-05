import { beforeEach, describe, expect, it } from "vitest";
import { composeRootOf, extractRecipients, extractSubject, findBody, findSendButtons } from "../src/gmail";
import { composeHtml, mount } from "./fixtures";

beforeEach(() => {
  document.body.innerHTML = "";
});

describe("send button and compose root", () => {
  it("finds the send button whatever language the tooltip is in", () => {
    mount(composeHtml({ tooltip: "Enviar" }));
    expect(findSendButtons(document)).toHaveLength(1);
  });

  it("scopes the compose root to one dialog when several are open", () => {
    mount(composeHtml({ to: ["a@example.com"] }) + composeHtml({ to: ["b@example.com"] }));
    const [first, second] = findSendButtons(document);
    const firstRoot = composeRootOf(first!);
    const secondRoot = composeRootOf(second!);
    expect(firstRoot).not.toBe(secondRoot);
    expect(extractRecipients(firstRoot!)).toEqual(["a@example.com"]);
    expect(extractRecipients(secondRoot!)).toEqual(["b@example.com"]);
  });

  it("keeps the root inside the compose form, not the whole page", () => {
    mount(composeHtml());
    const root = composeRootOf(findSendButtons(document)[0]!)!;
    expect(root.tagName).toBe("FORM");
  });

  it("returns null for a send button with no message body nearby", () => {
    mount('<div><div role="button" class="aoO">Send</div></div>');
    expect(composeRootOf(findSendButtons(document)[0]!)).toBeNull();
  });

  it("finds the message body inside the compose root", () => {
    mount(composeHtml());
    const root = composeRootOf(findSendButtons(document)[0]!)!;
    expect(findBody(root)?.textContent).toBe("Hello");
  });
});

describe("recipients and subject", () => {
  it("reads and de-duplicates recipients from the hidden field and the chips", () => {
    mount(composeHtml({ to: ["Dana@Brightfield.co", "lee@example.com"] }));
    const root = composeRootOf(findSendButtons(document)[0]!)!;
    expect(extractRecipients(root)).toEqual(["dana@brightfield.co", "lee@example.com"]);
  });

  it("ignores cc recipients when the to row has recipients", () => {
    mount(composeHtml({ to: ["dana@brightfield.co"], cc: ["boss@example.com"] }));
    const root = composeRootOf(findSendButtons(document)[0]!)!;
    expect(extractRecipients(root)).toEqual(["dana@brightfield.co"]);
  });

  it("falls back to any recipient chip outside cc and bcc", () => {
    mount(`
      <div role="dialog"><div class="row"><span email="reply@example.com">Reply</span></div>
      <div name="cc"><span email="boss@example.com">Boss</span></div>
      <div role="textbox" g_editable="true" contenteditable="true"></div>
      <div role="button" class="aoO">Send</div></div>`);
    const root = composeRootOf(findSendButtons(document)[0]!)!;
    expect(extractRecipients(root)).toEqual(["reply@example.com"]);
  });

  it("returns an empty list when there are no recipients", () => {
    mount(composeHtml({ to: [] }));
    const root = composeRootOf(findSendButtons(document)[0]!)!;
    expect(extractRecipients(root)).toEqual([]);
  });

  it("reads the subject field, and falls back to the thread heading for replies", () => {
    mount(composeHtml({ subject: "  Quarterly numbers " }));
    expect(extractSubject(composeRootOf(findSendButtons(document)[0]!)!)).toBe("Quarterly numbers");

    mount(`<h2 class="hP">Re: Contract</h2>${composeHtml({ withSubjectField: false })}`);
    expect(extractSubject(composeRootOf(findSendButtons(document)[0]!)!)).toBe("Re: Contract");
  });
});
