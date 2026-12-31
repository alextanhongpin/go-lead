import type { components } from "./schema.gen";

type Schemas = components["schemas"];
export type Lead = Schemas["Lead"];
export type LeadStatus = Lead["status"];
export type LeadSource = Lead["source"];
export type LeadEvent = Schemas["LeadEvent"];
export type LeadList = Schemas["LeadList"];
export type LeadStats = Schemas["LeadStats"];
export type LeadInput = Schemas["CreateLeadRequest"];
export type LeadPatch = Schemas["UpdateLeadRequest"];
export type ImportResult = Schemas["ImportResult"];
export type Form = Schemas["Form"];
export type FormInput = Required<Schemas["SaveFormRequest"]>;
export type PublicForm = Schemas["PublicForm"];
export type Submission = Schemas["SubmitFormRequest"];
export type User = Schemas["User"];

export type LeadQuery = {
  q?: string;
  status?: string;
  source?: string;
  form_id?: string;
  due_by?: string;
  sort?: "recent" | "score" | "due";
  limit?: number;
};

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

const TOKEN_KEY = "leadline.token";
let onSignedOut = () => {};

export const session = {
  get token() {
    return localStorage.getItem(TOKEN_KEY);
  },
  start(token: string) {
    localStorage.setItem(TOKEN_KEY, token);
  },
  end() {
    localStorage.removeItem(TOKEN_KEY);
    onSignedOut();
  },
  /** Runs when the user signs out or the token stops working. */
  onEnd(fn: () => void) {
    onSignedOut = fn;
  },
};

async function send(method: string, path: string, body?: unknown): Promise<Response> {
  const headers: Record<string, string> = {};
  const token = session.token;
  const isPublic = path.startsWith("/public/") || path.startsWith("/auth/");
  if (token && !isPublic) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";

  let res: Response;
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, "network", "Can't reach the server. Check your connection and try again.");
  }
  if (res.ok) return res;

  if (res.status === 401 && !isPublic) session.end();
  const error = await res.json().then(
    (b) => b?.error,
    () => undefined,
  );
  throw new ApiError(
    res.status,
    error?.code ?? "unknown",
    error?.message ?? `The server answered with an error (${res.status}).`,
  );
}

async function data<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await send(method, path, body);
  return ((await res.json()) as { data: T }).data;
}

export function queryString(params: Record<string, string | number | undefined>) {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== "") q.set(k, String(v));
  const s = q.toString();
  return s ? `?${s}` : "";
}

const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";

export const api = {
  signup: (b: Schemas["CreateUserRequest"]) => data<Schemas["SignupResult"]>("POST", "/auth/signup", b),
  login: (b: Schemas["LoginRequest"]) => data<Schemas["Token"]>("POST", "/auth/login", b),
  me: () => data<User>("GET", "/me"),

  leads: async (query: LeadQuery, cursor?: string) =>
    (await (await send("GET", `/leads${queryString({ ...query, cursor })}`)).json()) as LeadList,
  lead: (id: number) => data<Lead>("GET", `/leads/${id}`),
  createLead: (b: LeadInput) => data<Lead>("POST", "/leads", b),
  updateLead: (id: number, b: LeadPatch) => data<Lead>("PATCH", `/leads/${id}`, b),
  deleteLead: (id: number) => send("DELETE", `/leads/${id}`),
  importLeads: (leads: LeadInput[]) => data<ImportResult>("POST", "/leads/import", { leads }),
  exportLeads: async (query: LeadQuery) => (await send("GET", `/leads/export${queryString(query)}`)).blob(),
  events: async (id: number, cursor?: string) =>
    (await (await send("GET", `/leads/${id}/events${queryString({ limit: 30, cursor })}`)).json()) as Schemas["LeadEventList"],
  logEvent: (id: number, b: Schemas["CreateLeadEventRequest"]) => data<LeadEvent>("POST", `/leads/${id}/events`, b),
  stats: () => data<LeadStats>("GET", `/stats${queryString({ tz: timezone })}`),

  /** Every form; the API pages them by 100. */
  forms: async () => {
    const all: Form[] = [];
    let cursor = "";
    do {
      const page = (await (await send("GET", `/forms${queryString({ limit: 100, cursor })}`)).json()) as Schemas["FormList"];
      all.push(...page.data);
      cursor = page.next_cursor;
    } while (cursor);
    return all;
  },
  createForm: (b: FormInput) => data<Form>("POST", "/forms", b),
  updateForm: (id: number, b: FormInput) => data<Form>("PUT", `/forms/${id}`, b),
  deleteForm: (id: number) => send("DELETE", `/forms/${id}`),

  publicForm: (slug: string) => data<PublicForm>("GET", `/public/forms/${encodeURIComponent(slug)}`),
  submit: (slug: string, b: Submission) => send("POST", `/public/forms/${encodeURIComponent(slug)}/submissions`, b),
};
