import type { LeadSource, LeadStatus } from "../api/client";

export const STATUSES: { id: LeadStatus; label: string }[] = [
  { id: "new", label: "New" },
  { id: "contacted", label: "Contacted" },
  { id: "qualified", label: "Qualified" },
  { id: "proposal", label: "Proposal" },
  { id: "won", label: "Won" },
  { id: "lost", label: "Lost" },
];

export const SOURCES: { id: LeadSource; label: string }[] = [
  { id: "form", label: "Form" },
  { id: "referral", label: "Referral" },
  { id: "event", label: "Event" },
  { id: "outbound", label: "Outbound" },
  { id: "import", label: "Import" },
  { id: "other", label: "Other" },
];

export const statusLabel = (id: string) => STATUSES.find((s) => s.id === id)?.label ?? id;
export const sourceLabel = (id: string) => SOURCES.find((s) => s.id === id)?.label ?? id;

const compact = new Intl.NumberFormat("en", { notation: "compact", maximumFractionDigits: 1 });
export const formatValue = (n: number) => compact.format(n);
export const plural = (n: number, one: string, many = `${one}s`) => `${n.toLocaleString("en")} ${n === 1 ? one : many}`;

/** A calendar date in the user's timezone, as YYYY-MM-DD. */
export function isoDate(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/** The date `days` from now, as YYYY-MM-DD. */
export function daysFromNow(days: number, now = new Date()): string {
  return isoDate(new Date(now.getFullYear(), now.getMonth(), now.getDate() + days));
}

/** Parses YYYY-MM-DD as local midnight; `new Date(string)` would use UTC. */
export function localDate(iso: string): Date {
  const [y = 0, m = 1, d = 1] = iso.split("-").map(Number);
  return new Date(y, m - 1, d);
}

export function daysUntil(iso: string, now = new Date()): number {
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  return Math.round((localDate(iso).getTime() - today.getTime()) / 86_400_000);
}

export function dueLabel(iso: string, now = new Date()): string {
  const days = daysUntil(iso, now);
  if (days === 0) return "Today";
  if (days === 1) return "Tomorrow";
  if (days < 0) return `${plural(-days, "day")} late`;
  return shortDate(localDate(iso), now);
}

export function shortDate(d: Date, now = new Date()): string {
  return d.toLocaleDateString("en", {
    day: "numeric",
    month: "short",
    year: d.getFullYear() === now.getFullYear() ? undefined : "numeric",
  });
}

export function ago(iso: string, now = new Date()): string {
  const minutes = Math.floor((now.getTime() - new Date(iso).getTime()) / 60_000);
  if (minutes < 1) return "just now";
  if (minutes < 60) return `${minutes} min ago`;
  if (minutes < 60 * 24) return `${Math.floor(minutes / 60)} h ago`;
  if (minutes < 60 * 24 * 7) return `${plural(Math.floor(minutes / 60 / 24), "day")} ago`;
  return shortDate(new Date(iso), now);
}
