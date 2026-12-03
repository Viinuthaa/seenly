import { FaqList } from "@/components/FaqList";
import { Reveal } from "@/components/Reveal";
import { faqs } from "@/lib/faq";

export function Faq() {
  const schema = {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: faqs.map((f) => ({
      "@type": "Question",
      name: f.question,
      acceptedAnswer: { "@type": "Answer", text: f.answer },
    })),
  };

  return (
    <section id="faq" aria-labelledby="faq-heading" className="px-4 py-24 sm:px-6">
      <script type="application/ld+json" dangerouslySetInnerHTML={{ __html: JSON.stringify(schema) }} />
      <div className="mx-auto max-w-3xl">
        <Reveal>
          <h2 id="faq-heading" className="heading-2">
            Questions, answered plainly.
          </h2>
          <p className="body-3 mt-4 max-w-copy text-ink-soft">
            What Seenly collects, who can see it, and where open tracking falls short.
          </p>
        </Reveal>
        <Reveal className="mt-12" delay={80}>
          <FaqList items={faqs} />
        </Reveal>
      </div>
    </section>
  );
}
