const styleId = "seenly-style";

const css = `
.seenly-toggle{display:inline-flex;align-items:center;gap:8px;margin-left:12px;padding:0 12px;height:36px;border:1px solid #dadce0;border-radius:18px;background:#fff;color:#3c4043;font:500 13px/1 "Google Sans",Roboto,Arial,sans-serif;cursor:pointer;vertical-align:middle;transition:background-color .2s,border-color .2s,color .2s}
.seenly-toggle:hover{background:#f6f8fc}
.seenly-toggle[aria-checked="true"]{border-color:#188038;background:#e6f4ea;color:#137333}
.seenly-track{position:relative;width:28px;height:16px;border-radius:8px;background:#bdc1c6;transition:background-color .2s}
.seenly-track::after{content:"";position:absolute;top:2px;left:2px;width:12px;height:12px;border-radius:50%;background:#fff;transition:transform .2s}
.seenly-toggle[aria-checked="true"] .seenly-track{background:#188038}
.seenly-toggle[aria-checked="true"] .seenly-track::after{transform:translateX(12px)}
.seenly-note{display:inline-block;margin-left:12px;max-width:280px;color:#b3261e;font:400 12px/1.3 Roboto,Arial,sans-serif;vertical-align:middle}
`;

export type Toggle = {
  element: HTMLButtonElement;
  isOn(): boolean;
  hasNote(): boolean;
  setNote(message: string | null): void;
};

export function ensureStyles(doc: Document): void {
  if (doc.getElementById(styleId)) return;
  const style = doc.createElement("style");
  style.id = styleId;
  style.textContent = css;
  doc.head.appendChild(style);
}

export function createToggle(doc: Document): Toggle {
  const element = doc.createElement("button");
  element.type = "button";
  element.className = "seenly-toggle";
  element.setAttribute("role", "switch");
  element.setAttribute("aria-checked", "false");
  element.setAttribute("data-seenly", "toggle");
  element.title = "Track when this email is opened";

  const track = doc.createElement("span");
  track.className = "seenly-track";
  const label = doc.createElement("span");
  label.textContent = "Track email";
  element.append(track, label);

  const note = doc.createElement("span");
  note.className = "seenly-note";
  note.setAttribute("role", "status");
  note.hidden = true;

  element.addEventListener("click", (event) => {
    event.stopPropagation();
    element.setAttribute("aria-checked", String(element.getAttribute("aria-checked") !== "true"));
    note.hidden = true;
  });
  element.addEventListener("mousedown", (event) => event.stopPropagation());
  element.addEventListener("mouseup", (event) => event.stopPropagation());

  return {
    element,
    isOn: () => element.getAttribute("aria-checked") === "true",
    hasNote: () => !note.hidden && note.textContent !== "",
    setNote(message) {
      if (!note.isConnected) element.insertAdjacentElement("afterend", note);
      note.textContent = message ?? "";
      note.hidden = message === null;
    },
  };
}
