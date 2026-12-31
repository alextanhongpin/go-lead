import type { LeadInput, LeadSource } from "../api/client";
import { SOURCES } from "./format";

/** Parses RFC 4180 CSV. The delimiter (comma, semicolon or tab) is guessed from the first line. */
export function parseCsv(text: string): string[][] {
  text = text.replace(/^\uFEFF/, "");
  const firstLine = text.slice(0, text.search(/[\r\n]|$/));
  const delimiter = [",", ";", "\t"].reduce((best, d) =>
    firstLine.split(d).length > firstLine.split(best).length ? d : best,
  );

  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let quoted = false;
  const endRow = () => {
    row.push(cell);
    if (row.some((c) => c.trim() !== "")) rows.push(row);
    row = [];
    cell = "";
  };

  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quoted) {
      if (c !== '"') cell += c;
      else if (text[i + 1] === '"') {
        cell += '"';
        i++;
      } else quoted = false;
    } else if (c === '"' && cell === "") quoted = true;
    else if (c === delimiter) {
      row.push(cell);
      cell = "";
    } else if (c === "\n" || c === "\r") {
      if (c === "\r" && text[i + 1] === "\n") i++;
      endRow();
    } else cell += c;
  }
  if (cell !== "" || row.length > 0) endRow();
  return rows;
}

export const IMPORT_FIELDS = [
  { id: "name", label: "Name", match: /^(full.?|contact.?|lead.?)?name$/ },
  { id: "first_name", label: "First name", match: /^(first|given).?name$/ },
  { id: "last_name", label: "Last name", match: /^(last|family|sur).?name$/ },
  { id: "email", label: "Email", match: /e.?mail/ },
  { id: "company", label: "Company", match: /company|organi[sz]ation|account/ },
  { id: "title", label: "Job title", match: /title|role|position/ },
  { id: "phone", label: "Phone", match: /phone|mobile|tel/ },
  { id: "website", label: "Website", match: /website|url|domain/ },
  { id: "value", label: "Value", match: /value|amount|deal/ },
  { id: "source", label: "Source", match: /^(lead.?)?source$/ },
  { id: "service", label: "Service", match: /service|interest/ },
  { id: "campaign", label: "Campaign", match: /campaign|utm/ },
  { id: "message", label: "Message", match: /message|notes?|comment/ },
] as const;

export type ImportField = (typeof IMPORT_FIELDS)[number]["id"];
/** One entry per CSV column; "" skips the column. */
export type Mapping = (ImportField | "")[];

/** Guesses the field of each column from its header, using each field once. */
export function guessMapping(header: string[]): Mapping {
  const used = new Set<string>();
  return header.map((h) => {
    const key = h.trim().toLowerCase();
    const field = IMPORT_FIELDS.find((f) => !used.has(f.id) && f.match.test(key));
    if (!field) return "";
    used.add(field.id);
    return field.id;
  });
}

/** Reads "$1,200.50" as 1201, and anything without digits as 0. */
export function parseValue(text: string): number {
  const n = Number(text.replace(/[^0-9.]/g, ""));
  return Number.isFinite(n) ? Math.round(n) : 0;
}

export function toLead(row: string[], mapping: Mapping): LeadInput {
  const get = (id: ImportField) => {
    const i = mapping.indexOf(id);
    // Undo the apostrophe that our own export puts before formula-like text.
    return i < 0 ? "" : (row[i] ?? "").trim().replace(/^'(?=[=+\-@])/, "");
  };
  const source = get("source").toLowerCase();
  return {
    name: get("name") || [get("first_name"), get("last_name")].filter(Boolean).join(" "),
    email: get("email"),
    company: get("company"),
    title: get("title"),
    phone: get("phone"),
    website: get("website"),
    value: parseValue(get("value")),
    source: SOURCES.some((s) => s.id === source) ? (source as LeadSource) : "import",
    campaign: get("campaign"),
    service: get("service"),
    message: get("message"),
  };
}
