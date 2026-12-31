import { useMutation } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { api, type LeadInput } from "./api/client";
import { useRefreshLeads } from "./data";
import { parseValue } from "./lib/csv";
import { SOURCES } from "./lib/format";
import { Dialog, Field, useToast } from "./ui";

export function NewLead({ onClose }: { onClose: () => void }) {
  const refresh = useRefreshLeads();
  const toast = useToast();
  const navigate = useNavigate();
  const create = useMutation({
    mutationFn: api.createLead,
    onSuccess: (lead) => {
      void refresh();
      toast(`${lead.name} added`);
      onClose();
      navigate(`?lead=${lead.id}`);
    },
  });

  return (
    <Dialog title="Add a lead" onClose={onClose}>
      <form
        className="fields"
        onSubmit={(e) => {
          e.preventDefault();
          const f = Object.fromEntries(new FormData(e.currentTarget)) as Record<string, string>;
          create.mutate({ ...f, value: parseValue(f.value ?? "") } as LeadInput);
        }}
      >
        <Field label="Name">
          <input id="new-name" name="name" autoFocus required maxLength={200} />
        </Field>
        <Field label="Email">
          <input id="new-email" name="email" type="email" maxLength={320} />
        </Field>
        <Field label="Company">
          <input id="new-company" name="company" maxLength={200} />
        </Field>
        <Field label="Job title">
          <input id="new-title" name="title" maxLength={200} />
        </Field>
        <Field label="Phone">
          <input id="new-phone" name="phone" type="tel" maxLength={50} />
        </Field>
        <Field label="Wants">
          <input id="new-service" name="service" maxLength={100} />
        </Field>
        <Field label="Estimated value">
          <input id="new-value" name="value" inputMode="numeric" />
        </Field>
        <Field label="Source">
          <select id="new-source" name="source" defaultValue="outbound">
            {SOURCES.map((s) => (
              <option key={s.id} value={s.id}>
                {s.label}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Follow up on">
          <input id="new-follow-up" name="follow_up_on" type="date" />
        </Field>
        {create.error && (
          <p className="form-error wide" role="alert">
            {create.error.message}
          </p>
        )}
        <div className="actions wide">
          <button type="submit" className="primary" disabled={create.isPending}>
            Add lead
          </button>
        </div>
      </form>
    </Dialog>
  );
}
