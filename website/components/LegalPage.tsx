import Link from "next/link";
import { ArrowLeft } from "@phosphor-icons/react/dist/ssr";
import { Logo } from "@/components/Logo";
import { Footer } from "@/components/Footer";

type LegalPageProps = {
  title: string;
  updated?: string;
  children: React.ReactNode;
};

export function LegalPage({ title, updated, children }: LegalPageProps) {
  return (
    <>
      <header className="px-4 pt-4 sm:px-6">
        <div className="mx-auto flex max-w-3xl items-center justify-between gap-4 rounded-2xl border border-surface-four bg-surface-one p-2">
          <Link href="/" className="flex items-center gap-2 rounded-lg px-2 py-1" aria-label="Seenly home">
            <Logo className="size-6" />
            <span className="title-2">Seenly</span>
          </Link>
          <Link
            href="/"
            className="button-sm flex items-center gap-2 rounded-lg px-3 py-2 text-ink-soft transition-colors duration-300 ease-base hover:bg-surface-three hover:text-ink"
          >
            <ArrowLeft className="size-4" weight="bold" aria-hidden="true" />
            Back to Seenly
          </Link>
        </div>
      </header>
      <main id="main" className="px-4 py-16 sm:px-6">
        <article className="mx-auto max-w-3xl">
          <h1 className="heading-2">{title}</h1>
          {updated && <p className="caption-2 mt-4 text-ink-soft">Last updated {updated}</p>}
          <div className="mt-12 flex flex-col gap-8">{children}</div>
        </article>
      </main>
      <Footer />
    </>
  );
}

export function LegalSection({ heading, children }: { heading: string; children: React.ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <h2 className="heading-5">{heading}</h2>
      <div className="body-3 flex flex-col gap-3 text-ink-soft">{children}</div>
    </section>
  );
}
