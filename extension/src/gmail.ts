export const sendButtonSelector = 'div[role="button"].aoO, div[role="button"][data-tooltip^="Send"]';
export const bodySelector = 'div[role="textbox"][g_editable="true"], div[aria-label="Message Body"][contenteditable="true"]';

const emailPattern = /[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}/gi;

export function findSendButtons(scope: ParentNode): HTMLElement[] {
  return Array.from(scope.querySelectorAll<HTMLElement>(sendButtonSelector));
}

const composeBoundary = 'form, div[role="dialog"]';
const maxLevels = 10;

export function composeRootOf(sendButton: HTMLElement): HTMLElement | null {
  let root: HTMLElement | null = null;
  let node = sendButton.parentElement;
  for (let level = 0; node && level < maxLevels; level++, node = node.parentElement) {
    if (node.querySelectorAll(sendButtonSelector).length !== 1) break;
    if (!node.querySelector(bodySelector)) continue;
    root = node;
    if (node.matches(composeBoundary)) break;
  }
  return root;
}

export function findBody(root: HTMLElement): HTMLElement | null {
  return root.querySelector<HTMLElement>(bodySelector);
}

function emailsIn(text: string): string[] {
  return (text.match(emailPattern) ?? []).map((e) => e.toLowerCase());
}

function unique(values: string[]): string[] {
  return Array.from(new Set(values));
}

export function extractRecipients(root: HTMLElement): string[] {
  const fromFields = Array.from(root.querySelectorAll<HTMLInputElement>('input[name="to"], textarea[name="to"]')).flatMap(
    (field) => emailsIn(field.value ?? ""),
  );
  const fromRow = Array.from(root.querySelectorAll<HTMLElement>('[name="to"] [email], [name="to"] [data-hovercard-id]')).flatMap(
    (chip) => emailsIn(chip.getAttribute("email") ?? chip.getAttribute("data-hovercard-id") ?? ""),
  );
  const direct = unique([...fromFields, ...fromRow]);
  if (direct.length > 0) return direct;

  const loose = Array.from(root.querySelectorAll<HTMLElement>("[email], [data-hovercard-id]"))
    .filter((chip) => !chip.closest('[name="cc"], [name="bcc"]'))
    .flatMap((chip) => emailsIn(chip.getAttribute("email") ?? chip.getAttribute("data-hovercard-id") ?? ""));
  return unique(loose);
}

export function extractSubject(root: HTMLElement): string {
  const field = root.querySelector<HTMLInputElement>('input[name="subjectbox"]');
  const typed = field?.value.trim();
  if (typed) return typed;
  return document.querySelector("h2.hP")?.textContent?.trim() ?? "";
}
