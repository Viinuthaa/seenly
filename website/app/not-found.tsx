import Link from "next/link";
import { Logo } from "@/components/Logo";

export default function NotFound() {
  return (
    <main id="main" className="flex min-h-screen flex-col items-center justify-center gap-6 px-4 text-center">
      <Logo className="size-12" />
      <h1 className="heading-3">This page does not exist.</h1>
      <p className="body-3 max-w-copy text-ink-soft">
        The link may be old, or the address may have a typo. The home page has everything Seenly offers.
      </p>
      <Link
        href="/"
        className="button-md rounded-lg bg-ink px-3 py-2 text-surface-base transition-[transform,background-color] duration-300 ease-base hover:bg-[#e6e6e6] active:scale-[0.98]"
      >
        Back to Seenly
      </Link>
    </main>
  );
}
