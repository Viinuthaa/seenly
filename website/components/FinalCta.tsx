import { CtaButton } from "@/components/CtaButton";
import { Reveal } from "@/components/Reveal";
import { site } from "@/lib/site";

export function FinalCta() {
  return (
    <section aria-labelledby="cta-heading" className="px-4 pb-24 pt-8 sm:px-6">
      <Reveal>
        <div className="mx-auto max-w-6xl rounded-3xl border border-surface-four bg-surface-one px-6 py-16 sm:px-12">
          <h2 id="cta-heading" className="heading-2 max-w-copy">
            Find out which emails got read.
          </h2>
          <p className="body-3 mt-4 max-w-copy text-ink-soft">
            Seenly is free, needs no credit card, and you can remove the extension at any time.
          </p>
          <div className="mt-8 flex flex-col items-start gap-4">
            <CtaButton />
            {!site.chromeStoreUrl && (
              <p className="caption-2 text-ink-soft">Installs from GitHub in about a minute. No store account needed.</p>
            )}
          </div>
        </div>
      </Reveal>
    </section>
  );
}
