import Link from "next/link";
import { Logo } from "@/components/Logo";

const links = [
  { href: "/#how-it-works", label: "How it works" },
  { href: "/#faq", label: "FAQ" },
  { href: "/install", label: "Install" },
  { href: "/privacy", label: "Privacy policy" },
  { href: "/terms", label: "Terms" },
];

export function Footer() {
  return (
    <footer className="px-4 pb-12 sm:px-6">
      <div className="mx-auto flex max-w-6xl flex-col gap-6 rounded-3xl border border-surface-four p-6 md:flex-row md:items-center md:justify-between">
        <Link href="/" className="flex items-center gap-2 rounded-lg" aria-label="Seenly home">
          <Logo className="size-6" />
          <span className="title-2">Seenly</span>
        </Link>
        <nav aria-label="Footer">
          <ul className="flex flex-wrap gap-x-6 gap-y-2">
            {links.map((l) => (
              <li key={l.href}>
                <Link
                  href={l.href}
                  className="title-4 text-ink-soft transition-colors duration-300 ease-base hover:text-ink"
                >
                  {l.label}
                </Link>
              </li>
            ))}
          </ul>
        </nav>
        <p className="caption-2 text-ink-soft">&copy; 2026 Seenly. All rights reserved.</p>
      </div>
    </footer>
  );
}
