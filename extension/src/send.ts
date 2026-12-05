import { extractRecipients, extractSubject, findBody, sendButtonSelector } from "./gmail";
import type { CreatedEmail, Reply } from "./messages";
import { insertPixel, removePixels } from "./pixel";
import { toggles } from "./registry";

export type SendDeps = {
  apiUrl: string;
  createEmail: (recipient: string, subject: string) => Promise<Reply<CreatedEmail>>;
};

const unknownRecipient = "Unknown recipient";

function composeRootFor(node: Node | null): HTMLElement | null {
  for (let el = node instanceof HTMLElement ? node : (node?.parentElement ?? null); el; el = el.parentElement) {
    if (toggles.has(el)) return el;
  }
  return null;
}

function replayClick(button: HTMLElement): void {
  for (const type of ["mousedown", "mouseup", "click"]) {
    button.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true }));
  }
}

function failureNote(reply: Extract<Reply<CreatedEmail>, { ok: false }>): string {
  if (reply.code === "signed_out") {
    return "Sign in from the Seenly toolbar icon to track this email. Press Send again to send it untracked.";
  }
  return "Seenly could not track this email. Press Send again to send it untracked.";
}

export function installSendInterceptor(doc: Document, deps: SendDeps): () => void {
  const allowOnce = new WeakSet<HTMLElement>();
  const pending = new WeakSet<HTMLElement>();

  async function trackAndSend(root: HTMLElement, button: HTMLElement): Promise<void> {
    const toggle = toggles.get(root);
    const body = findBody(root);
    if (!toggle || !body) {
      allowOnce.add(root);
      replayClick(button);
      return;
    }

    pending.add(root);
    toggle.element.setAttribute("aria-busy", "true");
    try {
      const recipient = extractRecipients(root).join(", ") || unknownRecipient;
      const reply = await deps.createEmail(recipient, extractSubject(root));
      if (reply.ok) {
        insertPixel(body, reply.data.pixelUrl, deps.apiUrl);
        toggle.setNote(null);
      } else {
        toggle.setNote(failureNote(reply));
        return;
      }
    } finally {
      pending.delete(root);
      toggle.element.removeAttribute("aria-busy");
    }

    allowOnce.add(root);
    replayClick(button);
  }

  function intercept(event: Event, root: HTMLElement, button: HTMLElement): void {
    if (allowOnce.delete(root)) return;

    const toggle = toggles.get(root);
    const body = findBody(root);

    if (!toggle?.isOn()) {
      if (body) removePixels(body, deps.apiUrl);
      return;
    }

    event.preventDefault();
    event.stopImmediatePropagation();
    if (pending.has(root)) return;

    if (toggle.hasNote()) {
      toggle.setNote(null);
      if (body) removePixels(body, deps.apiUrl);
      allowOnce.add(root);
      replayClick(button);
      return;
    }

    void trackAndSend(root, button);
  }

  const onClick = (event: MouseEvent) => {
    const button = (event.target as Element | null)?.closest<HTMLElement>(sendButtonSelector);
    if (!button) return;
    const root = composeRootFor(button);
    if (root) intercept(event, root, button);
  };

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;
    const root = composeRootFor(event.target as Node | null);
    const button = root?.querySelector<HTMLElement>(sendButtonSelector);
    if (root && button) intercept(event, root, button);
  };

  doc.addEventListener("click", onClick, true);
  doc.addEventListener("keydown", onKeyDown, true);
  return () => {
    doc.removeEventListener("click", onClick, true);
    doc.removeEventListener("keydown", onKeyDown, true);
  };
}
