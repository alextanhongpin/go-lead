import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Copy, ExternalLink, Plus } from "lucide-react";
import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { api, type Form, type FormInput } from "../api/client";
import { useForms } from "../data";
import { FormView } from "../form-view";
import { plural } from "../lib/format";
import { ConfirmButton, Field, LoadError, useToast } from "../ui";

const BLANK: FormInput = {
  name: "",
  headline: "Let's talk",
  intro: "",
  button_label: "Send",
  thanks: "Thanks. We'll be in touch shortly.",
  ask_company: true,
  ask_title: false,
  ask_phone: false,
  ask_message: true,
  active: true,
};

export default function FormsPage() {
  const { id } = useParams();
  const forms = useForms();
  if (forms.error) return <LoadError error={forms.error} retry={() => forms.refetch()} />;
  if (!forms.data) return <p className="loading">Loading…</p>;
  if (id === "new") return <Editor key="new" />;
  if (id) {
    const form = forms.data.find((f) => String(f.id) === id);
    if (form) return <Editor key={form.id} form={form} />;
    return (
      <div className="empty">
        <p>This form no longer exists.</p>
        <Link to="/forms">See your forms</Link>
      </div>
    );
  }
  return <FormList forms={forms.data} />;
}

function FormList({ forms }: { forms: Form[] }) {
  return (
    <>
      <header className="page-head">
        <h1>Forms</h1>
        <Link className="button primary" to="/forms/new">
          <Plus size={18} /> New form
        </Link>
      </header>
      {forms.length === 0 && (
        <div className="empty">
          <p>Make a form, share its link or put it on your website, and every answer becomes a scored lead.</p>
        </div>
      )}
      <ul className="form-list">
        {forms.map((f) => (
          <li key={f.id}>
            <Link to={`/forms/${f.id}`} className="who">
              <b>{f.name}</b>
              <small>{f.active ? "Open" : "Closed"}</small>
            </Link>
            <dl>
              <div>
                <dt>Views</dt>
                <dd>{f.views.toLocaleString("en")}</dd>
              </div>
              <div>
                <dt>Answers</dt>
                <dd>{f.submissions.toLocaleString("en")}</dd>
              </div>
              <div>
                <dt>Answer rate</dt>
                <dd>{f.views ? `${Math.min(100, Math.round((f.submissions / f.views) * 100))}%` : "–"}</dd>
              </div>
            </dl>
            <Link to={`/leads?form_id=${f.id}`}>See leads</Link>
          </li>
        ))}
      </ul>
    </>
  );
}

const ASKS = [
  ["ask_company", "Company"],
  ["ask_title", "Job title"],
  ["ask_phone", "Phone"],
  ["ask_message", "Message"],
] as const;

function Editor({ form }: { form?: Form }) {
  const [draft, setDraft] = useState<FormInput>(() => {
    if (!form) return BLANK;
    const { name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active } = form;
    return { name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active };
  });
  const client = useQueryClient();
  const navigate = useNavigate();
  const toast = useToast();
  const set = (patch: Partial<FormInput>) => setDraft((d) => ({ ...d, ...patch }));

  const save = useMutation({
    mutationFn: () => (form ? api.updateForm(form.id, draft) : api.createForm(draft)),
    onSuccess: async (saved) => {
      await client.invalidateQueries({ queryKey: ["forms"] });
      toast(form ? "Form saved" : "Form published");
      if (!form) navigate(`/forms/${saved.id}`, { replace: true });
    },
  });
  const remove = useMutation({
    mutationFn: () => api.deleteForm(form!.id),
    onSuccess: async () => {
      navigate("/forms", { replace: true });
      await client.invalidateQueries({ queryKey: ["forms"] });
      toast("Form deleted. Its leads are still here.");
    },
    onError: (e) => toast(e.message, "error"),
  });

  return (
    <>
      <header className="page-head">
        <h1>{form ? form.name : "New form"}</h1>
        {form && (
          <p>
            {plural(form.views, "view")}, {plural(form.submissions, "answer")}
          </p>
        )}
      </header>
      {form && <Share form={form} />}
      <div className="editor">
        <form
          className="fields one"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate();
          }}
        >
          <Field label="Form name" hint="Only you see this.">
            <input id="form-name" required maxLength={100} autoFocus={!form} value={draft.name} onChange={(e) => set({ name: e.target.value })} />
          </Field>
          <Field label="Headline">
            <input id="form-headline" required maxLength={200} value={draft.headline} onChange={(e) => set({ headline: e.target.value })} />
          </Field>
          <Field label="Introduction">
            <textarea id="form-intro" rows={3} maxLength={1000} value={draft.intro} onChange={(e) => set({ intro: e.target.value })} />
          </Field>
          <fieldset>
            <legend>Ask for name, email and</legend>
            {ASKS.map(([key, label]) => (
              <label className="toggle" key={key}>
                <input id={`form-${key}`} type="checkbox" checked={draft[key]} onChange={(e) => set({ [key]: e.target.checked })} />
                {label}
              </label>
            ))}
          </fieldset>
          <Field label="Button">
            <input id="form-button" maxLength={40} value={draft.button_label} onChange={(e) => set({ button_label: e.target.value })} />
          </Field>
          <Field label="Message after sending">
            <input id="form-thanks" maxLength={500} value={draft.thanks} onChange={(e) => set({ thanks: e.target.value })} />
          </Field>
          <label className="toggle">
            <input id="form-active" type="checkbox" checked={draft.active} onChange={(e) => set({ active: e.target.checked })} />
            Accept answers
          </label>
          {save.error && (
            <p className="form-error" role="alert">
              {save.error.message}
            </p>
          )}
          <div className="actions">
            <button type="submit" className="primary" disabled={save.isPending}>
              {form ? "Save changes" : "Publish form"}
            </button>
            {form && <ConfirmButton label="Delete form" confirm="Delete for good" onConfirm={() => remove.mutate()} />}
          </div>
        </form>
        <section className="preview" aria-label="Preview">
          <FormView form={draft} preview />
        </section>
      </div>
    </>
  );
}

function Share({ form }: { form: Form }) {
  const [campaign, setCampaign] = useState("");
  const toast = useToast();
  const link = `${location.origin}/f/${form.slug}${campaign.trim() ? `?campaign=${encodeURIComponent(campaign.trim())}` : ""}`;
  const embed = `<iframe src="${link}" title="Contact form" width="100%" height="640" style="border:0"></iframe>`;
  const copy = async (text: string, what: string) => {
    try {
      await navigator.clipboard.writeText(text);
      toast(`${what} copied`);
    } catch {
      toast("The browser blocked copying. Select the link and copy it by hand.", "error");
    }
  };
  return (
    <section className="share">
      <Field label="Link">
        <input id="share-link" readOnly value={link} onFocus={(e) => e.target.select()} />
      </Field>
      <Field label="Campaign (optional)">
        <input id="share-campaign" placeholder="spring-newsletter" value={campaign} onChange={(e) => setCampaign(e.target.value)} />
      </Field>
      <div className="actions">
        <button type="button" onClick={() => copy(link, "Link")}>
          <Copy size={16} /> Copy link
        </button>
        <button type="button" onClick={() => copy(embed, "Embed code")}>
          <Copy size={16} /> Copy embed code
        </button>
        <a className="button" href={link} target="_blank" rel="noreferrer">
          <ExternalLink size={16} /> Open
        </a>
      </div>
    </section>
  );
}
