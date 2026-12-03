import { Reveal } from "@/components/Reveal";

const benefits = [
  {
    title: "Opens you can trust",
    body: "Each open is rated human, automatic or unknown with a confidence score. The rating uses the mail client signature and how long after sending the open happened.",
  },
  {
    title: "Stays inside Gmail",
    body: "The switch sits beside Send. There is no second inbox to check, no dashboard to open, and nothing added to your message that a reader can see.",
  },
  {
    title: "Track only what matters",
    body: "Turn tracking off for any single email before you send it. Personal messages stay untracked.",
  },
  {
    title: "Collects less by design",
    body: "Seenly stores no message bodies. Tracking tokens and IP addresses are saved only as keyed hashes, and data is deleted after 90 days.",
  },
];

export function Benefits() {
  return (
    <section id="benefits" aria-labelledby="benefits-heading" className="px-4 py-24 sm:px-6">
      <div className="mx-auto grid max-w-6xl gap-12 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)] lg:gap-16">
        <Reveal className="min-w-0 lg:sticky lg:top-24 lg:self-start">
          <h2 id="benefits-heading" className="heading-2 max-w-copy">
            Know which opens were real.
          </h2>
          <p className="body-3 mt-4 max-w-copy text-ink-soft">
            Seenly keeps open tracking simple and keeps your recipients&rsquo; data to a minimum.
          </p>
        </Reveal>

        <ol className="flex min-w-0 flex-col">
          {benefits.map((b, i) => (
            <li key={b.title}>
              {i > 0 && <div className="h-px bg-surface-four" aria-hidden="true" />}
              <Reveal delay={i * 80} className="grid grid-cols-[40px_minmax(0,1fr)] gap-4 py-8 sm:grid-cols-[64px_minmax(0,1fr)]">
                <span className="caption-1 pt-1 font-mono text-ink-soft">{String(i + 1).padStart(2, "0")}</span>
                <div className="min-w-0">
                  <h3 className="title-1">{b.title}</h3>
                  <p className="body-3 mt-2 text-ink-soft">{b.body}</p>
                </div>
              </Reveal>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
