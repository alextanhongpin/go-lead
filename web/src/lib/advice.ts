import type { Form, LeadStats } from "../api/client";
import { formatValue, plural, sourceLabel } from "./format";

/** A reading of the user's own numbers, shown next to a tip. */
export type Reading = { text: string; /** Worth acting on now. */ act: boolean };

const leadsIn = (s: LeadStats, ...statuses: string[]) => s.statuses.filter((x) => statuses.includes(x.status)).reduce((n, x) => n + x.leads, 0);
const from = (s: LeadStats, source: string) => s.sources.find((x) => x.source === source);

/** Fewer visits than this say nothing about how well a page works. */
const MIN_VISITS = 30;

export const advice = {
  page(forms: Form[]): Reading {
    const open = forms.filter((f) => f.active && f.services.length > 0).length;
    return open > 0 ? { text: `You have ${plural(open, "open request page")}.`, act: false } : { text: "You have no open request page yet.", act: true };
  },

  /** The open page that loses the most visitors, if any has enough visits. */
  conversion(forms: Form[]): Reading {
    const rate = (f: Form) => f.submissions / f.views;
    const worst = forms.filter((f) => f.active && f.views >= MIN_VISITS).sort((a, b) => rate(a) - rate(b))[0];
    if (!worst) return { text: `No page has ${MIN_VISITS} visits yet, which is too few to judge.`, act: false };
    return { text: `“${worst.name}” got ${plural(worst.submissions, "answer")} from ${plural(worst.views, "visit")}.`, act: worst.submissions === 0 };
  },

  sharing(s: LeadStats): Reading {
    const recent = s.days.reduce((n, d) => n + d.leads, 0);
    return { text: recent > 0 ? `${plural(recent, "new lead")} in the last 30 days.` : "No new leads in the last 30 days.", act: recent === 0 };
  },

  speed(s: LeadStats): Reading {
    const waiting = leadsIn(s, "new");
    return waiting > 0
      ? { text: `${plural(waiting, "new lead")} ${waiting === 1 ? "is" : "are"} waiting for a first contact.`, act: true }
      : { text: "No new lead is waiting.", act: false };
  },

  followUp(s: LeadStats): Reading {
    if (s.overdue > 0) return { text: `${plural(s.overdue, "follow-up")} ${s.overdue === 1 ? "is" : "are"} late.`, act: true };
    return { text: s.due > 0 ? `${plural(s.due, "follow-up")} due today.` : "No follow-up is late.", act: false };
  },

  referrals(s: LeadStats): Reading {
    const r = from(s, "referral");
    if (r) return { text: `${plural(r.leads, "referral")} so far, ${r.won} won.`, act: false };
    const won = leadsIn(s, "won");
    return won > 0 ? { text: `${plural(won, "customer")} won and no referral yet.`, act: true } : { text: "No referrals yet.", act: false };
  },

  review(s: LeadStats): Reading {
    const best = [...s.sources].sort((a, b) => b.won - a.won)[0];
    if (!best || best.won === 0) return { text: "Nothing won yet, so there is nothing to compare.", act: false };
    return { text: `${sourceLabel(best.source)} has won the most: ${best.won} of ${plural(best.leads, "lead")}.`, act: false };
  },
};

/** Which steps of the tutorial the user's own data shows as done. */
export function tutorialProgress(s: LeadStats, forms: Form[]) {
  const won = s.statuses.find((x) => x.status === "won");
  return {
    publish: forms.some((f) => f.services.length > 0),
    share: forms.some((f) => f.services.length > 0 && f.views > 0),
    receive: (from(s, "form")?.leads ?? 0) > 0,
    contact: leadsIn(s, "contacted", "qualified", "proposal", "won", "lost") > 0,
    move: leadsIn(s, "qualified", "proposal", "won") > 0,
    win: (won?.leads ?? 0) > 0,
    wonValue: formatValue(won?.value ?? 0),
  };
}
