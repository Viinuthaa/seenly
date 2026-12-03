import { GoogleLogo } from "@phosphor-icons/react/dist/ssr";
import { Reveal } from "@/components/Reveal";

const steps = [
  {
    title: "Add it to Chrome",
    body: "Install the extension and sign in with Google. Sign in is how Seenly knows which account your tracked emails belong to.",
    fragment: "signin",
  },
  {
    title: "Switch on Seenly",
    body: "Look beside Gmail's Send button and turn on Track email. Leave it off for any message you do not want to track.",
    fragment: "toggle",
  },
  {
    title: "Read the results",
    body: "Open times and ratings appear in the extension popup as recipients read. Nothing to refresh, nothing to export.",
    fragment: "open",
  },
] as const;

function Fragment({ kind }: { kind: (typeof steps)[number]["fragment"] }) {
  if (kind === "signin") {
    return (
      <div className="flex items-center gap-3 rounded-lg bg-surface-two px-4 py-4">
        <GoogleLogo className="size-6" weight="bold" aria-hidden="true" />
        <span className="button-sm">Sign in with Google</span>
      </div>
    );
  }
  if (kind === "toggle") {
    return (
      <div className="flex items-center gap-4 rounded-lg bg-surface-two px-4 py-4">
        <span className="button-sm rounded-lg bg-ink px-3 py-2 text-surface-base">Send</span>
        <span className="flex items-center gap-2">
          <span className="relative h-6 w-10 rounded-full bg-human">
            <span className="absolute right-1 top-1 size-4 rounded-full bg-surface-base" />
          </span>
          <span className="caption-1">Track email</span>
        </span>
      </div>
    );
  }
  return (
    <div className="rounded-lg bg-surface-two px-4 py-4">
      <div className="flex items-center justify-between gap-4">
        <span className="flex items-center gap-2">
          <span className="size-2 rounded-full bg-human" />
          <span className="body-5 text-human">Human</span>
          <span className="caption-4 font-mono text-ink-soft">85%</span>
        </span>
        <span className="caption-4 font-mono text-ink-soft">9:14 AM</span>
      </div>
    </div>
  );
}

export function HowItWorks() {
  return (
    <section id="how-it-works" aria-labelledby="how-heading" className="px-4 py-24 sm:px-6">
      <div className="mx-auto max-w-6xl">
        <Reveal>
          <h2 id="how-heading" className="heading-2 max-w-copy">
            Set it up once, then track with one switch.
          </h2>
          <p className="body-3 mt-4 max-w-copy text-ink-soft">
            Setup takes under a minute. After that, tracking is one switch beside Send.
          </p>
        </Reveal>

        <ol className="mt-12 flex flex-col gap-4">
          {steps.map((step, i) => (
            <li key={step.title}>
              <Reveal delay={i * 80}>
                <div className="grid items-center gap-6 rounded-3xl border border-surface-four bg-surface-one p-4 md:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] md:gap-8">
                  <div className="flex min-w-0 gap-4 px-2 py-2 md:px-4">
                    <span className="caption-1 pt-1 font-mono text-ink-soft">{String(i + 1).padStart(2, "0")}</span>
                    <div className="min-w-0">
                      <h3 className="heading-6">{step.title}</h3>
                      <p className="body-3 mt-2 text-ink-soft">{step.body}</p>
                    </div>
                  </div>
                  <div aria-hidden="true" className="min-w-0">
                    <Fragment kind={step.fragment} />
                  </div>
                </div>
              </Reveal>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
