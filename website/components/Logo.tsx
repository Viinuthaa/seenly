export function Logo({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" className={className} aria-hidden="true">
      <circle cx="15" cy="17" r="8" fill="none" stroke="currentColor" strokeWidth="3" />
      <circle cx="22.5" cy="9.5" r="4" fill="#4ADE80" />
    </svg>
  );
}
