import { describe, expect, it } from "vitest";
import type { Form, LeadStats } from "../api/client";
import { advice, tutorialProgress } from "./advice";

const stats = (statuses: Record<string, number> = {}, sources: LeadStats["sources"] = [], more: Partial<LeadStats> = {}): LeadStats => ({
  statuses: Object.entries(statuses).map(([status, leads]) => ({ status, leads, value: leads * 1000 })) as LeadStats["statuses"],
  sources,
  days: [],
  due: 0,
  overdue: 0,
  ...more,
});
const form = (f: Partial<Form>) => ({ name: "F", active: true, services: ["A"], views: 0, submissions: 0, ...f }) as Form;

describe("advice", () => {
  it("counts only open pages that list services", () => {
    expect(advice.page([form({}), form({ active: false }), form({ services: [] })])).toEqual({ text: "You have 1 open request page.", act: false });
    expect(advice.page([]).act).toBe(true);
  });
  it("names the page that loses the most visitors, and only with enough visits", () => {
    expect(advice.conversion([form({ views: 29 })]).text).toContain("too few");
    expect(advice.conversion([form({ name: "Good", views: 100, submissions: 20 }), form({ name: "Bad", views: 200, submissions: 10 })]).text).toBe(
      "“Bad” got 10 answers from 200 visits.",
    );
  });
  it("says what is waiting or late", () => {
    expect(advice.speed(stats({ new: 1 }))).toEqual({ text: "1 new lead is waiting for a first contact.", act: true });
    expect(advice.followUp(stats({}, [], { due: 3, overdue: 2 }))).toEqual({ text: "2 follow-ups are late.", act: true });
    expect(advice.followUp(stats({}, [], { due: 3 })).act).toBe(false);
  });
  it("suggests referrals once there is a customer to ask", () => {
    expect(advice.referrals(stats({ won: 2 })).act).toBe(true);
    expect(advice.referrals(stats()).act).toBe(false);
  });
  it("names the source that won the most, not the biggest", () => {
    const text = advice.review(stats({}, [{ source: "form", leads: 50, won: 1 }, { source: "referral", leads: 5, won: 3 }])).text;
    expect(text).toBe("Referral has won the most: 3 of 5 leads.");
  });
});

describe("tutorialProgress", () => {
  it("has nothing done for a new account", () => {
    expect(Object.values(tutorialProgress(stats(), [])).some((v) => v === true)).toBe(false);
  });
  it("does not count a lost lead as moved forward", () => {
    expect(tutorialProgress(stats({ lost: 1 }), [])).toMatchObject({ contact: true, move: false, win: false });
  });
});
