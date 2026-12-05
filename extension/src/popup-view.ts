import { afterSend, classLabel, clockTime, readStatus } from "./format";
import type { AuthStatus, EmailSummary, OpenRecord, Reply, Request } from "./messages";

type Send = <T>(request: Request) => Promise<Reply<T>>;

type View =
  | { kind: "loading" }
  | { kind: "signedOut"; error?: string }
  | { kind: "signingIn" }
  | { kind: "list"; email: string; emails: EmailSummary[]; error?: string };

const refreshMs = 10_000;

function el<K extends keyof HTMLElementTagNameMap>(tag: K, className?: string, text?: string): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

export function mountPopup(root: HTMLElement, send: Send, now: () => Date = () => new Date()): () => void {
  let view: View = { kind: "loading" };
  const expanded = new Set<string>();
  const opens = new Map<string, OpenRecord[] | "loading" | "error">();
  let account = "";
  let timer: ReturnType<typeof setInterval> | undefined;

  function header(email?: string): HTMLElement {
    const bar = el("header", "bar");
    const brand = el("div", "brand");
    brand.append(el("span", "mark"), el("span", "name", "Seenly"));
    bar.append(brand);
    if (email) {
      const out = el("button", "link", "Sign out");
      out.type = "button";
      out.addEventListener("click", () => void signOut());
      bar.append(out);
    }
    return bar;
  }

  function signedOutView(error?: string, busy = false): HTMLElement {
    const wrap = el("div", "panel");
    wrap.append(header());
    wrap.append(el("h1", "title", "See who opened your email."));
    wrap.append(el("p", "muted", "Sign in with Google to track emails from your Gmail compose window."));
    const button = el("button", "primary", busy ? "Waiting for Google..." : "Sign in with Google");
    button.type = "button";
    button.disabled = busy;
    button.addEventListener("click", () => void signIn());
    wrap.append(button);
    if (error) {
      const note = el("p", "error", error);
      note.setAttribute("role", "alert");
      wrap.append(note);
    }
    return wrap;
  }

  function openRow(open: OpenRecord): HTMLElement {
    const row = el("li", "open");
    const top = el("div", "open-top");
    const label = el("span", `tone ${open.classification}`);
    label.append(el("span", "dot"), document.createTextNode(classLabel(open.classification)));
    top.append(label, el("span", "mono soft", `${open.confidence}%`), el("span", "mono soft right", clockTime(open.openedAt)));
    row.append(top, el("p", "tiny soft", afterSend(open.secondsSinceSend)));
    return row;
  }

  function emailCard(email: EmailSummary): HTMLElement {
    const open = expanded.has(email.id);
    const card = el("li", "card");
    const head = el("button", "card-head");
    head.type = "button";
    head.setAttribute("aria-expanded", String(open));
    head.append(el("span", "subject", email.subject || "(no subject)"), el("span", "soft recipient", email.recipient));

    const counts = el("span", "counts");
    const human = el("span", "tone human");
    human.append(el("span", "dot"), document.createTextNode(`${email.humanOpenCount} human`));
    const auto = el("span", "tone automatic");
    auto.append(el("span", "dot"), document.createTextNode(`${email.automaticOpenCount} automatic`));
    counts.append(human, auto);
    head.append(counts, el("span", "tiny soft", readStatus(email, now())));
    head.addEventListener("click", () => void toggle(email.id));
    card.append(head);

    if (open) {
      const state = opens.get(email.id);
      const body = el("div", "card-body");
      if (state === "loading" || state === undefined) body.append(el("p", "tiny soft", "Loading opens..."));
      else if (state === "error") body.append(el("p", "tiny error", "Could not load the opens for this email."));
      else if (state.length === 0) body.append(el("p", "tiny soft", "No opens recorded yet."));
      else {
        const list = el("ul", "opens");
        state.forEach((o) => list.append(openRow(o)));
        body.append(list);
      }
      card.append(body);
    }
    return card;
  }

  function listView(current: Extract<View, { kind: "list" }>): HTMLElement {
    const wrap = el("div", "panel");
    wrap.append(header(current.email));
    wrap.append(el("p", "tiny soft account", current.email));
    if (current.error) {
      const note = el("p", "error", current.error);
      note.setAttribute("role", "alert");
      wrap.append(note);
    }
    if (current.emails.length === 0) {
      wrap.append(el("p", "muted", "No tracked emails yet. Turn on Track email when you write a message in Gmail."));
    } else {
      const list = el("ul", "cards");
      current.emails.forEach((e) => list.append(emailCard(e)));
      wrap.append(list);
    }
    return wrap;
  }

  function render(): void {
    root.replaceChildren();
    if (view.kind === "loading") root.append(el("p", "muted pad", "Loading..."));
    else if (view.kind === "signedOut") root.append(signedOutView(view.error));
    else if (view.kind === "signingIn") root.append(signedOutView(undefined, true));
    else root.append(listView(view));
  }

  async function loadList(): Promise<void> {
    const reply = await send<EmailSummary[]>({ type: "emails:list" });
    if (reply.ok) {
      view = { kind: "list", email: account, emails: reply.data };
    } else if (reply.code === "signed_out") {
      view = { kind: "signedOut", error: reply.error };
    } else if (view.kind === "list") {
      view = { ...view, error: reply.error };
    } else {
      view = { kind: "list", email: account, emails: [], error: reply.error };
    }
    render();
    for (const id of expanded) void loadOpens(id);
  }

  async function loadOpens(id: string): Promise<void> {
    if (!opens.has(id)) opens.set(id, "loading");
    const reply = await send<OpenRecord[]>({ type: "opens:list", emailId: id });
    opens.set(id, reply.ok ? reply.data : "error");
    render();
  }

  async function toggle(id: string): Promise<void> {
    if (expanded.has(id)) {
      expanded.delete(id);
      render();
      return;
    }
    expanded.add(id);
    render();
    await loadOpens(id);
  }

  async function signIn(): Promise<void> {
    view = { kind: "signingIn" };
    render();
    const reply = await send<AuthStatus>({ type: "auth:signin" });
    if (!reply.ok) {
      view = { kind: "signedOut", error: reply.error };
      render();
      return;
    }
    account = reply.data.email ?? "";
    await loadList();
  }

  async function signOut(): Promise<void> {
    await send<AuthStatus>({ type: "auth:signout" });
    expanded.clear();
    opens.clear();
    view = { kind: "signedOut" };
    render();
  }

  async function init(): Promise<void> {
    render();
    const status = await send<AuthStatus>({ type: "auth:status" });
    if (status.ok && status.data.signedIn) {
      account = status.data.email ?? "";
      await loadList();
    } else {
      view = { kind: "signedOut" };
      render();
    }
  }

  void init();
  timer = setInterval(() => {
    if (view.kind === "list") void loadList();
  }, refreshMs);

  return () => {
    if (timer !== undefined) clearInterval(timer);
    timer = undefined;
  };
}
