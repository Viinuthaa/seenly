export function ComposePreview() {
  return (
    <div
      role="img"
      aria-label="Gmail compose window with the Track email switch turned on, above the Seenly panel listing two opens: one rated human at 85 percent and one rated automatic at 95 percent"
      className="flex flex-col gap-3 rounded-3xl border border-surface-four bg-surface-one p-4"
    >
      <div aria-hidden="true" className="rounded-lg bg-surface-two p-4">
        <p className="title-5 text-ink-soft">New message</p>
        <div className="mt-4 flex items-baseline gap-3">
          <span className="caption-4 w-12 shrink-0 text-ink-soft">To</span>
          <span className="body-6 min-w-0 truncate">dana@brightfield.co</span>
        </div>
        <div className="my-2 h-px bg-surface-four" />
        <div className="flex items-baseline gap-3">
          <span className="caption-4 w-12 shrink-0 text-ink-soft">Subject</span>
          <span className="body-6 min-w-0 truncate">Updated proposal for Q1</span>
        </div>
        <div className="my-2 h-px bg-surface-four" />
        <p className="body-6 mt-4 text-ink-soft">
          Hi Dana, here is the revised scope we talked about. Let me know if the timeline works for your team.
        </p>
        <div className="mt-6 flex flex-wrap items-center gap-4">
          <span className="button-sm rounded-lg bg-ink px-3 py-2 text-surface-base">Send</span>
          <span className="flex items-center gap-2">
            <span className="relative h-6 w-10 rounded-full bg-human">
              <span className="absolute right-1 top-1 size-4 rounded-full bg-surface-base" />
            </span>
            <span className="caption-1">Track email</span>
          </span>
        </div>
      </div>

      <div aria-hidden="true" className="rounded-lg bg-surface-two p-4">
        <div className="flex items-center justify-between gap-4">
          <span className="title-4">Opens</span>
          <span className="caption-4 font-mono text-ink-soft">2 total</span>
        </div>
        <div className="my-3 h-px bg-surface-four" />
        <OpenRow tone="human" label="Human" confidence="85%" time="9:14 AM" detail="Gmail image proxy, 12 minutes after send" />
        <div className="my-3 h-px bg-surface-four" />
        <OpenRow tone="automatic" label="Automatic" confidence="95%" time="9:02 AM" detail="Security scanner, 2 seconds after send" />
      </div>
    </div>
  );
}

type OpenRowProps = {
  tone: "human" | "automatic";
  label: string;
  confidence: string;
  time: string;
  detail: string;
};

function OpenRow({ tone, label, confidence, time, detail }: OpenRowProps) {
  const dot = tone === "human" ? "bg-human" : "bg-automatic";
  const text = tone === "human" ? "text-human" : "text-automatic";
  return (
    <div>
      <div className="flex items-center justify-between gap-4">
        <span className="flex items-center gap-2">
          <span className={`size-2 rounded-full ${dot}`} />
          <span className={`body-5 ${text}`}>{label}</span>
          <span className="caption-4 font-mono text-ink-soft">{confidence}</span>
        </span>
        <span className="caption-4 font-mono text-ink-soft">{time}</span>
      </div>
      <p className="caption-5 mt-1 text-ink-soft">{detail}</p>
    </div>
  );
}
