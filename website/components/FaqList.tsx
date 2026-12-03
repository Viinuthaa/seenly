"use client";

import { useState } from "react";
import { Plus } from "@phosphor-icons/react";
import type { FaqItem } from "@/lib/faq";

export function FaqList({ items }: { items: FaqItem[] }) {
  const [openIndex, setOpenIndex] = useState<number | null>(null);

  return (
    <div className="flex flex-col gap-2">
      {items.map((item, i) => {
        const open = openIndex === i;
        return (
          <div key={item.question} className="rounded-2xl border border-surface-four bg-surface-one p-2">
            <h3>
              <button
                type="button"
                id={`faq-button-${i}`}
                aria-expanded={open}
                aria-controls={`faq-panel-${i}`}
                onClick={() => setOpenIndex(open ? null : i)}
                className="flex w-full items-center justify-between gap-4 rounded-lg px-3 py-2 text-left transition-colors duration-300 ease-base hover:bg-surface-two"
              >
                <span className="title-3">{item.question}</span>
                <Plus
                  className={`size-4 shrink-0 text-ink-soft transition-transform duration-500 ease-base ${open ? "rotate-45" : ""}`}
                  weight="bold"
                  aria-hidden="true"
                />
              </button>
            </h3>
            <div
              id={`faq-panel-${i}`}
              role="region"
              aria-labelledby={`faq-button-${i}`}
              hidden={!open}
              className="faq-answer px-3 pb-2"
            >
              <p className="body-3 mt-2 text-ink-soft">{item.answer}</p>
            </div>
          </div>
        );
      })}
    </div>
  );
}
