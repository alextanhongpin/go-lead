import { useMutation } from "@tanstack/react-query";
import { Check, Mail, Phone, StickyNote, Users } from "lucide-react";
import { type ReactNode, useState } from "react";
import { api, type Lead, type LeadEvent, type LeadPatch } from "./api/client";
import { useEvents, useForms, useLead, useRefreshLeads, useUpdateLead } from "./data";
import { parseValue } from "./lib/csv";
import { ago, daysFromNow, daysUntil, dueLabel, SOURCES, statusLabel } from "./lib/format";
import { ConfirmButton, Dialog, Field, LoadError, Score, StatusSelect, useToast } from "./ui";

export function LeadDrawer({ id, onClose }: { id: number; onClose: () => void }) {
  const lead = useLead(id);
  return (
    <Dialog side title={lead.data?.name ?? "Lead"} onClose={onClose}>
      {lead.error && <LoadError error={lead.error} retry={() => lead.refetch()} />}
      {lead.data && <Detail lead={lead.data} onClose={onClose} />}
    </Dialog>
  );
}

function Detail({ lead, onClose }: { lead: Lead; onClose: () => void }) {
  const update = useUpdateLead();
  const refresh = useRefreshLeads();
  const toast = useToast();
  const forms = useForms();
  const form = forms.data?.find((f) => f.id === lead.form_id);
  const save = (patch: LeadPatch, done = "Saved") => update.mutate({ id: lead.id, patch, done });
  const remove = useMutation({
    mutationFn: () => api.deleteLead(lead.id),
    onSuccess: () => {
      onClose();
      toast(`${lead.name} deleted`);
      // Asking for the deleted lead itself again would be a 404.
      void refresh(["leads", "stats"]);
    },
    onError: (e) => toast(e.message, "error"),
  });

  return (
    <>
      <div className="lead-head">
        <p>{[lead.title, lead.company].filter(Boolean).join(" at ") || "No company yet"}</p>
        {lead.service && (
          <p className="wants">
            Wants <b>{lead.service}</b>
          </p>
        )}
        <StatusSelect label="Stage" value={lead.status} onChange={(status) => save({ status }, `Moved to ${statusLabel(status)}`)} />
        {lead.email && (
          <a className="button" href={`mailto:${lead.email}`}>
            <Mail size={16} /> Email
          </a>
        )}
        {lead.phone && (
          <a className="button" href={`tel:${lead.phone.replace(/[^+\d]/g, "")}`}>
            <Phone size={16} /> Call
          </a>
        )}
      </div>

      <FollowUp lead={lead} save={save} />
      <Composer lead={lead} />
      <Timeline id={lead.id} />

      <section>
        <h3>Details</h3>
        <div className="fields">
          <Editable lead={lead} field="name" label="Name" save={save} />
          <Editable lead={lead} field="email" label="Email" type="email" save={save} />
          <Editable lead={lead} field="company" label="Company" save={save} />
          <Editable lead={lead} field="title" label="Job title" save={save} />
          <Editable lead={lead} field="phone" label="Phone" type="tel" save={save} />
          <Editable lead={lead} field="website" label="Website" save={save} />
          <Editable lead={lead} field="service" label="Wants" save={save} />
          <Editable lead={lead} field="value" label="Estimated value" save={save} />
          <Field label="Source">
            <select id="lead-source" value={lead.source} onChange={(e) => save({ source: e.target.value as Lead["source"] })}>
              {SOURCES.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.label}
                </option>
              ))}
            </select>
          </Field>
          <Editable lead={lead} field="campaign" label="Campaign" save={save} />
          {form && (
            <Field label="Came through">
              <output>{form.name}</output>
            </Field>
          )}
        </div>
      </section>

      <section>
        <h3>
          Why this score <Score value={lead.score} />
        </h3>
        <ul className="signals">
          {lead.signals?.map((s) => (
            <li key={s.label} className={s.met ? "met" : ""}>
              {s.met ? <Check size={16} aria-label="Yes" /> : <span aria-label="No">–</span>}
              {s.label}
              <b>{s.met ? `+${s.points}` : `${s.points} possible`}</b>
            </li>
          ))}
        </ul>
      </section>

      <div className="actions">
        <ConfirmButton label="Delete lead" confirm="Delete for good" onConfirm={() => remove.mutate()} />
      </div>
    </>
  );
}

const DELAYS = [
  { label: "Tomorrow", days: 1 },
  { label: "3 days", days: 3 },
  { label: "1 week", days: 7 },
];

function FollowUp({ lead, save }: { lead: Lead; save: (p: LeadPatch, done?: string) => void }) {
  const date = lead.follow_up_on;
  return (
    <section className={date && daysUntil(date) <= 0 ? "follow-up due" : "follow-up"}>
      <h3>{date ? `Follow up: ${dueLabel(date)}` : "No follow-up planned"}</h3>
      <div className="chips">
        {date && (
          <button type="button" onClick={() => save({ follow_up_on: "" }, "Follow-up done")}>
            <Check size={16} /> Done
          </button>
        )}
        {DELAYS.map((d) => (
          <button type="button" key={d.days} onClick={() => save({ follow_up_on: daysFromNow(d.days) }, `Follow-up set for ${d.label.toLowerCase()}`)}>
            {d.label}
          </button>
        ))}
        <input
          id="lead-follow-up"
          type="date"
          aria-label="Follow up on"
          key={date}
          defaultValue={date}
          onBlur={(e) => e.target.value !== date && save({ follow_up_on: e.target.value }, "Follow-up updated")}
        />
      </div>
    </section>
  );
}

const KINDS = [
  { id: "note", label: "Note", icon: StickyNote, placeholder: "What should you remember?" },
  { id: "call", label: "Call", icon: Phone, placeholder: "How did it go? (optional)" },
  { id: "email", label: "Email", icon: Mail, placeholder: "What did you send? (optional)" },
  { id: "meeting", label: "Meeting", icon: Users, placeholder: "What came out of it? (optional)" },
] as const;

function Composer({ lead }: { lead: Lead }) {
  const [kind, setKind] = useState<(typeof KINDS)[number]["id"]>("note");
  const [body, setBody] = useState("");
  const [next, setNext] = useState("");
  const refresh = useRefreshLeads();
  const toast = useToast();
  const current = KINDS.find((k) => k.id === kind)!;
  const log = useMutation({
    mutationFn: async () => {
      await api.logEvent(lead.id, { kind, body });
      // The entry is saved by now. Clear it first, so that a failure below
      // cannot make someone log the same call twice.
      setBody("");
      if (next) await api.updateLead(lead.id, { follow_up_on: next === "clear" ? "" : daysFromNow(Number(next)) });
    },
    onSuccess: () => {
      setNext("");
      toast(`${current.label} logged`);
    },
    onError: (e) => toast(e.message, "error"),
    onSettled: () => refresh(),
  });

  return (
    <form
      className="composer"
      onSubmit={(e) => {
        e.preventDefault();
        log.mutate();
      }}
    >
      <div className="segments" role="radiogroup" aria-label="What to log">
        {KINDS.map(({ id, label, icon: Icon }) => (
          <label key={id}>
            <input type="radio" name="kind" id={`log-${id}`} value={id} checked={kind === id} onChange={() => setKind(id)} />
            <Icon size={16} /> {label}
          </label>
        ))}
      </div>
      <textarea
        id="log-body"
        aria-label={`${current.label} text`}
        rows={2}
        maxLength={5000}
        required={kind === "note"}
        placeholder={current.placeholder}
        value={body}
        onChange={(e) => setBody(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit();
        }}
      />
      <div className="actions">
        <label className="inline">
          Then
          <select id="log-next" value={next} onChange={(e) => setNext(e.target.value)}>
            <option value="">keep the follow-up date</option>
            {DELAYS.map((d) => (
              <option key={d.days} value={d.days}>
                follow up: {d.label.toLowerCase()}
              </option>
            ))}
            {lead.follow_up_on && <option value="clear">mark the follow-up done</option>}
          </select>
        </label>
        <button type="submit" className="primary" disabled={log.isPending}>
          Log {current.label.toLowerCase()}
        </button>
      </div>
    </form>
  );
}

const EVENT_LABEL: Record<LeadEvent["kind"], string> = {
  created: "Added",
  submitted: "Form",
  status: "Stage",
  note: "Note",
  call: "Call",
  email: "Email",
  meeting: "Meeting",
};

function Timeline({ id }: { id: number }) {
  const events = useEvents(id);
  const list = events.data?.pages.flatMap((p) => p.data) ?? [];
  const text = (e: LeadEvent): ReactNode =>
    e.kind === "status" ? e.body.split(" → ").map(statusLabel).join(" → ") : e.body;
  return (
    <section>
      <h3>History</h3>
      {events.error && <LoadError error={events.error} retry={() => events.refetch()} />}
      <ol className="timeline">
        {list.map((e) => (
          <li key={e.id} className={e.kind}>
            <b>{EVENT_LABEL[e.kind]}</b>
            <time dateTime={e.created_at} title={new Date(e.created_at).toLocaleString()}>
              {ago(e.created_at)}
            </time>
            {e.body && <p>{text(e)}</p>}
          </li>
        ))}
      </ol>
      {events.hasNextPage && (
        <button type="button" className="quiet" disabled={events.isFetchingNextPage} onClick={() => events.fetchNextPage()}>
          Show older
        </button>
      )}
    </section>
  );
}

type TextField = "name" | "email" | "company" | "title" | "phone" | "website" | "campaign" | "service" | "value";

/** Saves when the user leaves the field. */
function Editable(props: { lead: Lead; field: TextField; label: string; type?: string; save: (p: LeadPatch) => void }) {
  const { lead, field } = props;
  const value = field === "value" ? (lead.value ? String(lead.value) : "") : lead[field];
  return (
    <Field label={props.label}>
      <input
        // A new value from the server replaces what is shown.
        key={value}
        id={`lead-${field}`}
        type={props.type ?? "text"}
        inputMode={field === "value" ? "numeric" : undefined}
        defaultValue={value}
        onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
        onBlur={(e) => {
          const el = e.currentTarget;
          const text = el.value.trim();
          if (text === value) return;
          if (!el.reportValidity() || (field === "name" && !text)) {
            el.value = value;
            return;
          }
          props.save(field === "value" ? { value: parseValue(text) } : { [field]: text });
        }}
      />
    </Field>
  );
}
