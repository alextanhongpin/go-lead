import { describe, expect, it } from "vitest";
import { guessMapping, parseCsv, parseValue, toLead } from "./csv";
import { daysFromNow, daysUntil, dueLabel } from "./format";

describe("parseCsv", () => {
  it("handles quotes, escaped quotes, newlines in cells and CRLF", () => {
    expect(parseCsv('name,note\r\n"Park, Ada","said ""hi""\nthen left"\r\n')).toEqual([
      ["name", "note"],
      ["Park, Ada", 'said "hi"\nthen left'],
    ]);
  });
  it("drops a BOM and blank lines, and keeps empty cells", () => {
    expect(parseCsv("\uFEFFa,b\n\n,2\n,,\n")).toEqual([["a", "b"], ["", "2"]]);
  });
  it("guesses semicolons and tabs", () => {
    expect(parseCsv("a;b\n1,5;2")).toEqual([["a", "b"], ["1,5", "2"]]);
    expect(parseCsv("a\tb\n1\t2")[1]).toEqual(["1", "2"]);
  });
  it("is empty for an empty file", () => expect(parseCsv("")).toEqual([]));
});

describe("import mapping", () => {
  it("guesses common headers and uses each field once", () => {
    expect(guessMapping(["First Name", "Last Name", "E-mail", "Work email", "Company name", "Job Title", "Shoe size"])).toEqual([
      "first_name", "last_name", "email", "", "company", "title", "",
    ]);
  });
  it("round-trips the header of our own export", () => {
    expect(guessMapping("name,email,company,title,phone,website,status,score,value,source,campaign,service,follow_up_on,last_contacted_at,created_at,message".split(","))).toEqual([
      "name", "email", "company", "title", "phone", "website", "", "", "value", "source", "campaign", "service", "", "", "", "message",
    ]);
  });
  it("builds a lead", () => {
    const lead = toLead(["Ada", "Park", "'=1+1", "Referral", "$1,200.50"], ["first_name", "last_name", "company", "source", "value"]);
    expect(lead).toMatchObject({ name: "Ada Park", company: "=1+1", source: "referral", value: 1201, email: "" });
    expect(toLead(["Trade fair"], ["source"]).source).toBe("import");
  });
  it("reads values", () => {
    expect(parseValue("n/a")).toBe(0);
    expect(parseValue("1.2.3")).toBe(0);
  });
});

describe("dates", () => {
  const now = new Date(2026, 11, 31, 23, 30);
  it("crosses the year in local time", () => {
    expect(daysFromNow(1, now)).toBe("2027-01-01");
    expect(daysUntil("2027-01-01", now)).toBe(1);
  });
  it("labels due dates", () => {
    expect(dueLabel("2026-12-31", now)).toBe("Today");
    expect(dueLabel("2027-01-01", now)).toBe("Tomorrow");
    expect(dueLabel("2026-12-30", now)).toBe("1 day late");
    expect(dueLabel("2027-01-10", now)).toBe("Jan 10, 2027");
  });
});
