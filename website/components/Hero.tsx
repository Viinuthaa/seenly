import { ShieldCheck } from "@phosphor-icons/react/dist/ssr";
import { CtaButton } from "@/components/CtaButton";
import { ComposePreview } from "@/components/ComposePreview";
import { Reveal } from "@/components/Reveal";
import { site } from "@/lib/site";

export function Hero() {
  return (
    <section aria-labelledby="hero-heading" className="px-4 pb-16 pt-24 sm:px-6 lg:pb-24">
      <div className="mx-auto grid max-w-6xl items-center gap-12 lg:grid-cols-2 lg:gap-16">
        <div className="min-w-0 max-w-copy">
          <h1 id="hero-heading" className="heading-1">
            <span className="heading-gradient max-w-full">
              <span className="block">See who opened your email,</span>
              <span className="block">right inside Gmail.</span>
            </span>
          </h1>
          <p className="title-2 mt-6 max-w-copy text-ink-soft text-pretty">
            Seenly adds a switch beside Send. Turn it on, send as usual, and every open appears with a rating that
            separates real readers from automatic scans.
          </p>
          <div className="mt-8 flex flex-col items-start gap-4">
            <CtaButton />
            <p className="caption-2 flex items-center gap-2 text-ink-soft">
              <ShieldCheck className="size-4 shrink-0" weight="bold" aria-hidden="true" />
              <span className="text-balance">Free, no credit card, and message bodies are never stored.</span>
            </p>
            {!site.chromeStoreUrl && (
              <p className="caption-2 text-ink-soft">Installs from GitHub in about a minute. No store account needed.</p>
            )}
          </div>
        </div>

        <Reveal delay={100} className="min-w-0">
          <ComposePreview />
        </Reveal>
      </div>
    </section>
  );
}
