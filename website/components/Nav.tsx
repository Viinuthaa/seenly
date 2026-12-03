"use client";

import { useEffect, useState } from "react";
import { Logo } from "@/components/Logo";
import { CtaButton } from "@/components/CtaButton";

const links = [
  { id: "benefits", label: "Benefits" },
  { id: "how-it-works", label: "How it works" },
  { id: "faq", label: "FAQ" },
];

const easing = "ease-base";

export function Nav() {
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState("");

  useEffect(() => {
    const targets = links
      .map((l) => document.getElementById(l.id))
      .filter((el): el is HTMLElement => el !== null);
    if (targets.length === 0) return;
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          const id = entry.target.id;
          if (entry.isIntersecting) setActive(id);
          else setActive((prev) => (prev === id ? "" : prev));
        }
      },
      { rootMargin: "-40% 0px -50% 0px" },
    );
    targets.forEach((t) => observer.observe(t));
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    document.documentElement.style.overflow = open ? "hidden" : "";
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      document.documentElement.style.overflow = "";
    };
  }, [open]);

  const line = `absolute left-0 top-1/2 h-0.5 w-4 rounded-full bg-ink transition-transform duration-500 ${easing}`;

  return (
    <header className="fixed inset-x-0 top-4 z-40 flex justify-center px-4">
      <nav
        aria-label="Main"
        className="relative z-50 flex w-full items-center justify-between gap-6 rounded-2xl border border-surface-four bg-surface-one/70 p-2 backdrop-blur-md sm:w-auto"
      >
        <a href="#main" className="flex items-center gap-2 rounded-lg px-2 py-1" aria-label="Seenly home">
          <Logo className="size-6 text-ink" />
          <span className="title-2">Seenly</span>
        </a>

        <ul className="hidden items-center gap-1 sm:flex">
          {links.map((l) => (
            <li key={l.id}>
              <a
                href={`#${l.id}`}
                aria-current={active === l.id ? "location" : undefined}
                className={`title-4 block rounded-lg px-3 py-2 transition-colors duration-300 ${easing} hover:bg-surface-three hover:text-ink ${
                  active === l.id ? "bg-surface-three text-ink" : "text-ink-soft"
                }`}
              >
                {l.label}
              </a>
            </li>
          ))}
        </ul>

        <div className="hidden sm:block">
          <CtaButton size="sm" label="Add to Chrome" />
        </div>

        <button
          type="button"
          className="relative size-10 rounded-lg transition-colors duration-300 ease-base hover:bg-surface-three sm:hidden"
          aria-expanded={open}
          aria-controls="mobile-menu"
          aria-label={open ? "Close menu" : "Open menu"}
          onClick={() => setOpen((v) => !v)}
        >
          <span className="absolute left-1/2 top-1/2 size-4 -translate-x-1/2 -translate-y-1/2">
            <span
              className={line}
              style={{ transform: open ? "translateY(-1px) rotate(45deg)" : "translateY(-5px)" }}
            />
            <span
              className={line}
              style={{ transform: open ? "translateY(-1px) rotate(-45deg)" : "translateY(3px)" }}
            />
          </span>
        </button>
      </nav>

      <div
        id="mobile-menu"
        data-open={open}
        className={`fixed inset-0 z-40 flex flex-col justify-center gap-4 bg-surface-base/95 px-6 backdrop-blur-xl transition-[opacity,visibility] duration-500 ${easing} sm:hidden ${
          open ? "visible opacity-100" : "invisible opacity-0"
        }`}
      >
        <ul className="flex flex-col gap-4">
          {links.map((l, i) => (
            <li
              key={l.id}
              className={`transition-[opacity,transform] duration-500 ${easing} ${
                open ? "translate-y-0 opacity-100" : "translate-y-6 opacity-0"
              }`}
              style={{ transitionDelay: open ? `${Math.min(i * 60, 400)}ms` : "0ms" }}
            >
              <a href={`#${l.id}`} onClick={() => setOpen(false)} className="heading-4 block py-2">
                {l.label}
              </a>
            </li>
          ))}
        </ul>
        <div
          className={`transition-[opacity,transform] duration-500 ${easing} ${
            open ? "translate-y-0 opacity-100" : "translate-y-6 opacity-0"
          }`}
          style={{ transitionDelay: open ? `${Math.min(links.length * 60, 400)}ms` : "0ms" }}
        >
          <CtaButton label="Add to Chrome" />
        </div>
      </div>
    </header>
  );
}
