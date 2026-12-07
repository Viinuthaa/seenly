import Link from "next/link";
import { GoogleChromeLogo } from "@phosphor-icons/react/dist/ssr";
import { site } from "@/lib/site";

type CtaButtonProps = {
  size?: "md" | "sm";
  label?: string;
  className?: string;
};

const base =
  "inline-flex items-center justify-center gap-2 rounded-lg px-3 py-2 transition-[transform,background-color,color] duration-300 ease-base";

export function CtaButton({ size = "md", label = "Add Seenly to Chrome", className = "" }: CtaButtonProps) {
  const text = size === "sm" ? "button-sm" : "button-md";
  const icon = size === "sm" ? "size-4" : "size-6";

  const look = `${base} ${text} bg-ink text-surface-base hover:bg-[#e6e6e6] active:scale-[0.98] ${className}`;

  if (!site.chromeStoreUrl) {
    return (
      <Link href="/install" className={look}>
        <GoogleChromeLogo className={icon} weight="bold" aria-hidden="true" />
        {label}
      </Link>
    );
  }

  return (
    <a href={site.chromeStoreUrl} className={look}>
      <GoogleChromeLogo className={icon} weight="bold" aria-hidden="true" />
      {label}
    </a>
  );
}
