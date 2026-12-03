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

  if (!site.chromeStoreUrl) {
    return (
      <button
        type="button"
        disabled
        aria-disabled="true"
        title="The Chrome Web Store listing is coming soon"
        className={`${base} ${text} cursor-not-allowed bg-surface-three text-ink-soft ${className}`}
      >
        <GoogleChromeLogo className={icon} weight="bold" aria-hidden="true" />
        {label}
      </button>
    );
  }

  return (
    <a
      href={site.chromeStoreUrl}
      className={`${base} ${text} bg-ink text-surface-base hover:bg-[#e6e6e6] active:scale-[0.98] ${className}`}
    >
      <GoogleChromeLogo className={icon} weight="bold" aria-hidden="true" />
      {label}
    </a>
  );
}
