import { composeRootOf, findSendButtons } from "./gmail";
import { toggles } from "./registry";
import { createToggle, ensureStyles } from "./toggle";

export function scan(doc: Document): void {
  for (const sendButton of findSendButtons(doc)) {
    const root = composeRootOf(sendButton);
    if (!root) continue;

    let toggle = toggles.get(root);
    if (toggle?.element.isConnected) continue;

    ensureStyles(doc);
    toggle ??= createToggle(doc);
    toggles.set(root, toggle);

    const anchor = sendButton.closest<HTMLElement>(".dC") ?? sendButton;
    anchor.insertAdjacentElement("afterend", toggle.element);
  }
}

export function start(doc: Document): () => void {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const schedule = () => {
    if (timer !== undefined) return;
    timer = setTimeout(() => {
      timer = undefined;
      scan(doc);
    }, 50);
  };

  const observer = new MutationObserver(schedule);
  observer.observe(doc.body, { childList: true, subtree: true });
  scan(doc);

  return () => {
    observer.disconnect();
    if (timer !== undefined) clearTimeout(timer);
  };
}
