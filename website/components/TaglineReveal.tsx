"use client";

import { useEffect, useRef, useState } from "react";

const sentences = [["Most trackers count every hit as a read."], ["Seenly tells you", "which ones were a person."]];

export function TaglineReveal() {
  const refs = useRef<(HTMLSpanElement | null)[]>([]);
  const [active, setActive] = useState<Set<number>>(new Set());
  const [reduced, setReduced] = useState(false);

  useEffect(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      setReduced(true);
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        const hit = entries.filter((e) => e.isIntersecting).map((e) => Number((e.target as HTMLElement).dataset.index));
        if (hit.length === 0) return;
        setActive((prev) => {
          const next = new Set(prev);
          hit.forEach((i) => next.add(i));
          return next;
        });
        entries.forEach((e) => {
          if (e.isIntersecting) observer.unobserve(e.target);
        });
      },
      { rootMargin: "0px 0px -35% 0px" },
    );
    refs.current.forEach((el) => el && observer.observe(el));
    return () => observer.disconnect();
  }, []);

  let index = 0;
  return (
    <section aria-label="What makes Seenly different" className="px-4 py-24 sm:px-6">
      <div className="mx-auto max-w-6xl">
        <p className="heading-3 max-w-copy">
          {sentences.map((segments, si) => (
            <span key={si} className={si === 0 ? "block" : "mt-6 block"}>
              {segments.map((segment) => (
                <span key={segment} className="block">
                  {segment.split(" ").map((word) => {
                    const i = index++;
                    const on = reduced || active.has(i);
                    return (
                      <span key={i}>
                        <span
                          ref={(el) => {
                            refs.current[i] = el;
                          }}
                          data-index={i}
                          className={`inline-block transition-colors duration-500 ease-base ${on ? "text-ink" : "text-white/30"}`}
                        >
                          {word}
                        </span>{" "}
                      </span>
                    );
                  })}
                </span>
              ))}
            </span>
          ))}
        </p>
      </div>
    </section>
  );
}
