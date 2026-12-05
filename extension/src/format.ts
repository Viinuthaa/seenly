import type { EmailSummary, OpenRecord } from "./messages";

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

function plural(count: number, unit: string): string {
  return `${count} ${unit}${count === 1 ? "" : "s"} ago`;
}

export function relativeTime(iso: string, now: Date): string {
  const then = new Date(iso);
  const elapsed = now.getTime() - then.getTime();
  if (Number.isNaN(elapsed)) return "";
  if (elapsed < minute) return "just now";
  if (elapsed < hour) return plural(Math.floor(elapsed / minute), "minute");
  if (elapsed < day) return plural(Math.floor(elapsed / hour), "hour");
  if (elapsed < 7 * day) return plural(Math.floor(elapsed / day), "day");
  return then.toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

export function clockTime(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "";
  return date.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
}

export function readStatus(email: EmailSummary, now: Date): string {
  if (email.humanOpenCount > 0 && email.lastHumanOpenedAt) {
    return `Read ${relativeTime(email.lastHumanOpenedAt, now)}`;
  }
  if (email.automaticOpenCount > 0) return "Only automatic opens so far";
  return "Not opened yet";
}

export function classLabel(classification: OpenRecord["classification"]): string {
  if (classification === "human") return "Human";
  if (classification === "automatic") return "Automatic";
  return "Unknown";
}

export function afterSend(seconds: number): string {
  if (seconds < 60) return `${seconds} ${seconds === 1 ? "second" : "seconds"} after send`;
  if (seconds < 3600) {
    const minutes = Math.floor(seconds / 60);
    return `${minutes} ${minutes === 1 ? "minute" : "minutes"} after send`;
  }
  if (seconds < 86_400) {
    const hours = Math.floor(seconds / 3600);
    return `${hours} ${hours === 1 ? "hour" : "hours"} after send`;
  }
  const days = Math.floor(seconds / 86_400);
  return `${days} ${days === 1 ? "day" : "days"} after send`;
}
