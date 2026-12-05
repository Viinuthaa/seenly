type ComposeOptions = {
  to?: string[];
  cc?: string[];
  subject?: string;
  tooltip?: string;
  withSubjectField?: boolean;
};

function chip(email: string): string {
  return `<span class="aoD" email="${email}" data-hovercard-id="${email}">${email}</span>`;
}

export function composeHtml(options: ComposeOptions = {}): string {
  const { to = ["dana@brightfield.co"], cc = [], subject = "Updated proposal", tooltip = "Send", withSubjectField = true } = options;
  return `
    <div role="dialog" class="nH Hd">
      <form>
        <div name="to" class="aoD hl">
          ${to.map(chip).join("")}
          <input type="hidden" name="to" value="${to.map((e) => `Someone <${e}>`).join(", ")}">
        </div>
        <div name="cc" class="aoD">${cc.map(chip).join("")}</div>
        ${withSubjectField ? `<input name="subjectbox" value="${subject}">` : ""}
        <div role="textbox" g_editable="true" contenteditable="true" aria-label="Message Body"><p>Hello</p></div>
        <div class="dC">
          <div role="button" class="T-I J-J5-Ji aoO v7 T-I-atl L3" data-tooltip="${tooltip}">Send</div>
          <div role="button" class="T-I">Schedule</div>
        </div>
      </form>
    </div>`;
}

export function mount(html: string): HTMLElement {
  document.body.innerHTML = html;
  return document.body;
}
