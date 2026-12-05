import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { scan, start } from "../src/scan";
import { composeHtml, mount } from "./fixtures";

beforeEach(() => {
  document.body.innerHTML = "";
  document.head.innerHTML = "";
});

afterEach(() => {
  document.body.innerHTML = "";
});

const toggles = () => document.querySelectorAll<HTMLElement>('[data-seenly="toggle"]');

describe("scan", () => {
  it("adds one switch beside Send in each compose window", () => {
    mount(composeHtml() + composeHtml());
    scan(document);
    scan(document);
    expect(toggles()).toHaveLength(2);
    const send = document.querySelector(".aoO")!;
    expect(send.closest(".dC")!.nextElementSibling).toBe(toggles()[0]);
  });

  it("starts switched off and flips when clicked", () => {
    mount(composeHtml());
    scan(document);
    const toggle = toggles()[0]!;
    expect(toggle.getAttribute("aria-checked")).toBe("false");
    toggle.click();
    expect(toggle.getAttribute("aria-checked")).toBe("true");
    toggle.click();
    expect(toggle.getAttribute("aria-checked")).toBe("false");
  });

  it("does not let a click on the switch reach Gmail", () => {
    mount(composeHtml());
    scan(document);
    let reached = false;
    document.body.addEventListener("click", () => (reached = true));
    toggles()[0]!.click();
    expect(reached).toBe(false);
  });

  it("puts the switch back, keeping its state, when Gmail removes it", () => {
    mount(composeHtml());
    scan(document);
    toggles()[0]!.click();
    toggles()[0]!.remove();
    scan(document);
    expect(toggles()).toHaveLength(1);
    expect(toggles()[0]!.getAttribute("aria-checked")).toBe("true");
  });

  it("does not carry the switch state into the next compose window", () => {
    mount(composeHtml());
    scan(document);
    toggles()[0]!.click();
    expect(toggles()[0]!.getAttribute("aria-checked")).toBe("true");

    mount(composeHtml());
    scan(document);
    expect(toggles()).toHaveLength(1);
    expect(toggles()[0]!.getAttribute("aria-checked")).toBe("false");
  });

  it("adds the stylesheet once", () => {
    mount(composeHtml() + composeHtml());
    scan(document);
    expect(document.querySelectorAll("#seenly-style")).toHaveLength(1);
  });

  it("ignores send buttons that are not inside a compose window", () => {
    mount('<div role="button" class="aoO">Send</div>');
    scan(document);
    expect(toggles()).toHaveLength(0);
  });
});

describe("start", () => {
  it("adds a switch to a compose window that opens later", async () => {
    mount("<div id='app'></div>");
    const stop = start(document);
    document.getElementById("app")!.innerHTML = composeHtml();
    await new Promise((resolve) => setTimeout(resolve, 150));
    expect(toggles()).toHaveLength(1);
    stop();
  });
});
