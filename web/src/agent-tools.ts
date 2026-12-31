import { api, type Lead, type LeadInput, type LeadPatch, type LeadQuery, type PublicForm, type Submission } from "./api/client";
import { daysFromNow, SOURCES, STATUSES } from "./lib/format";
import { pick, type Schema, type Tool } from "./webmcp";

const object = (properties: Record<string, Schema>, required: string[] = []): Schema => ({
  type: "object",
  properties,
  required,
  additionalProperties: false,
});
const text = (maxLength: number, description?: string): Schema => ({ type: "string", maxLength, ...(description && { description }) });
const date = (description: string): Schema => ({ type: "string", description: `${description}, as YYYY-MM-DD` });

const status: Schema = { type: "string", enum: STATUSES.map((s) => s.id) };
const source: Schema = { type: "string", enum: SOURCES.map((s) => s.id) };
const leadId: Schema = { type: "integer", minimum: 1, description: "The id of a lead, from find_leads" };

const leadFields = {
  name: text(200),
  email: text(320),
  company: text(200),
  title: text(200, "Job title"),
  phone: text(50),
  website: text(500),
  service: text(100, "What the lead asked for"),
  message: text(5000),
  source,
  status,
  value: { type: "integer", minimum: 0, description: "Estimated deal value in whole currency units" },
  follow_up_on: date("When to get back to the lead"),
};
const leadOutput: Schema = { type: "object", description: "A lead. score is 0 to 100; higher is more promising." };

/** Rejects anything but a lead id, which also keeps the input out of the URL's path. */
function id(input: Record<string, unknown>): number {
  const value = input.lead_id;
  if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 1) throw new Error("lead_id must be the id of a lead");
  return value;
}

const who = (lead: Lead) => lead.name || lead.email;

/**
 * What an agent can do for the signed-in user. It acts with the user's session,
 * so the server allows it exactly what it allows the user. Deleting, exporting
 * and publishing are left out on purpose.
 */
export function ownerTools(app: {
  /** Runs after a change, with a sentence that tells the user what happened. */
  changed: (message: string) => void;
  /** Opens a lead on the screen. */
  show: (id: number) => void;
}): Tool[] {
  return [
    {
      name: "find_leads",
      title: "Find leads",
      description: "Lists the user's leads, 20 at a time. Use due_only for the leads to follow up today, and sort by score for the most promising ones.",
      effect: "none",
      input: object({
        query: text(200, "Part of a name, email, company or service"),
        status,
        source,
        due_only: { type: "boolean", description: "Only open leads whose follow-up date is today or earlier" },
        sort: { type: "string", enum: ["recent", "score", "due"], description: "Defaults to recent" },
        cursor: { type: "string", description: "next_cursor of the previous page" },
      }),
      output: object({ leads: { type: "array", items: leadOutput }, next_cursor: { type: "string", description: "Empty on the last page" } }),
      run: async (input) => {
        const query = { ...pick(input, ["status", "source", "sort"]), limit: 20 } as LeadQuery;
        if (input.query) query.q = String(input.query);
        if (input.due_only === true) query.due_by = daysFromNow(0);
        const page = await api.leads(query, input.cursor ? String(input.cursor) : undefined);
        return { leads: page.data, next_cursor: page.next_cursor };
      },
    },
    {
      name: "get_lead",
      title: "Read a lead",
      description: "Returns one lead with the newest 30 entries of its history: form answers, calls, emails, meetings and notes.",
      effect: "none",
      input: object({ lead_id: leadId }, ["lead_id"]),
      output: object({ lead: leadOutput, history: { type: "array", items: { type: "object" } } }),
      run: async (input) => {
        const [lead, events] = await Promise.all([api.lead(id(input)), api.events(id(input))]);
        return { lead, history: events.data };
      },
    },
    {
      name: "get_pipeline_summary",
      title: "Summarise the pipeline",
      description: "Returns how many leads are in each stage and their value, where leads come from, new leads per day for 30 days, and how many follow-ups are due.",
      effect: "none",
      input: object({}),
      output: { type: "object" },
      run: () => api.stats(),
    },
    {
      name: "list_forms",
      title: "List forms and request pages",
      description: "Returns the user's public forms and service request pages with their link, services, views and answers.",
      effect: "none",
      input: object({}),
      output: object({ forms: { type: "array", items: { type: "object" } } }),
      run: async () => ({
        forms: (await api.forms()).map((f) => ({
          name: f.name,
          url: `${location.origin}/f/${f.slug}`,
          active: f.active,
          services: f.services,
          views: f.views,
          submissions: f.submissions,
        })),
      }),
    },
    {
      name: "show_lead",
      title: "Show a lead",
      description: "Opens a lead on the user's screen. It changes no data.",
      effect: "none",
      input: object({ lead_id: leadId }, ["lead_id"]),
      output: object({ lead: leadOutput }),
      run: async (input) => {
        const lead = await api.lead(id(input));
        app.show(lead.id);
        return { lead };
      },
    },
    {
      name: "add_lead",
      title: "Add a lead",
      description: "Adds a lead. A name or an email is required. It fails if the user already has a lead with that email.",
      effect: "modifies",
      input: object(leadFields),
      output: object({ lead: leadOutput }),
      run: async (input) => {
        const lead = await api.createLead(pick(input, Object.keys(leadFields)) as LeadInput);
        app.changed(`Agent added ${who(lead)}`);
        return { lead };
      },
    },
    {
      name: "update_lead",
      title: "Change a lead",
      description: "Changes the given fields of a lead and leaves the others. An empty follow_up_on clears the date.",
      effect: "modifies",
      input: object({ lead_id: leadId, ...leadFields }, ["lead_id"]),
      output: object({ lead: leadOutput }),
      run: async (input) => {
        const lead = await api.updateLead(id(input), pick(input, Object.keys(leadFields)) as LeadPatch);
        app.changed(`Agent changed ${who(lead)}`);
        return { lead };
      },
    },
    {
      name: "log_activity",
      title: "Log a call, email, meeting or note",
      description: "Records something that already happened with a lead. It does not call or email anyone. It can set the next follow-up date in the same step.",
      effect: "modifies",
      input: object(
        {
          lead_id: leadId,
          kind: { type: "string", enum: ["note", "call", "email", "meeting"] },
          body: text(5000, "What happened. Required for a note."),
          follow_up_on: date("The next follow-up"),
        },
        ["lead_id", "kind"],
      ),
      output: object({ lead: leadOutput }),
      run: async (input) => {
        const lead = id(input);
        await api.logEvent(lead, pick(input, ["kind", "body"]) as Parameters<typeof api.logEvent>[1]);
        try {
          const saved = input.follow_up_on ? await api.updateLead(lead, { follow_up_on: String(input.follow_up_on) }) : await api.lead(lead);
          app.changed(`Agent logged an entry for ${who(saved)}`);
          return { lead: saved };
        } catch (e) {
          app.changed("Agent logged an entry");
          throw new Error(`The entry was logged, so do not log it again, but the next step failed: ${e instanceof Error ? e.message : e}`);
        }
      },
    },
  ];
}

/** Lets a visitor's agent fill in the public form, with only what the form asks for. */
export function visitorTools(form: PublicForm, submit: (values: Submission) => Promise<unknown>): Tool[] {
  const asks = form.services.length > 0;
  const fields: Record<string, Schema> = {
    ...(asks && { service: { type: "string", enum: form.services, description: "What the user needs" } }),
    name: text(200),
    email: text(320, "Where the reply goes"),
    ...(form.ask_company && { company: text(200) }),
    ...(form.ask_title && { title: text(200, "Job title") }),
    ...(form.ask_phone && { phone: text(50) }),
    ...(form.ask_message && { message: text(5000, "What the user needs, in their own words") }),
  };
  const required = asks ? ["service", "name", "email"] : ["name", "email"];
  return [
    {
      name: asks ? "request_service" : "send_form",
      title: asks ? "Request a service" : "Send the form",
      description:
        "Sends the form on this page, with the user's contact details, to the business that owns it. It cannot be undone. Use only details that the user gave, and ask the user before sending.",
      effect: "consequential",
      input: object(fields, required),
      output: object({ message: { type: "string", description: "What the page tells the user" } }),
      run: async (input) => {
        const missing = required.filter((f) => typeof input[f] !== "string" || !(input[f] as string).trim());
        if (missing.length > 0) throw new Error(`Required: ${missing.join(", ")}`);
        await submit(pick(input, Object.keys(fields)) as Submission);
        return { message: form.thanks };
      },
    },
  ];
}
