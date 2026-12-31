import type { PublicForm, Submission } from "./api/client";
import { Field } from "./ui";

/** The form as visitors see it. The editor's preview renders the same component. */
export function FormView(props: {
  form: PublicForm;
  preview?: boolean;
  pending?: boolean;
  /** The service to select at first. */
  service?: string;
  error?: string;
  onSubmit?: (values: Submission) => void;
}) {
  const { form, preview } = props;
  // Ids must not repeat while the preview sits next to the editor.
  const id = (name: string) => (preview ? `preview-${name}` : name);
  const wanted = props.service?.trim().toLowerCase();
  const asks = form.services.length > 0;
  return (
    <form
      className={asks ? "public-form request" : "public-form"}
      onSubmit={(e) => {
        e.preventDefault();
        props.onSubmit?.(Object.fromEntries(new FormData(e.currentTarget)) as unknown as Submission);
      }}
    >
      <header>
        <h1>{form.headline || "Your headline"}</h1>
        {form.intro && <p>{form.intro}</p>}
      </header>
      {asks && (
        <fieldset className="services">
          <legend>What do you need?</legend>
          {form.services.map((s, i) => (
            <label key={i}>
              <input type="radio" id={id(`service-${i}`)} name="service" value={s} required defaultChecked={s.toLowerCase() === wanted} />
              {s}
            </label>
          ))}
        </fieldset>
      )}
      <Field label="Name">
        <input id={id("name")} name="name" required maxLength={200} autoComplete="name" />
      </Field>
      <Field label="Email">
        <input id={id("email")} name="email" type="email" required maxLength={320} autoComplete="email" />
      </Field>
      {form.ask_company && (
        <Field label="Company">
          <input id={id("company")} name="company" maxLength={200} autoComplete="organization" />
        </Field>
      )}
      {form.ask_title && (
        <Field label="Job title">
          <input id={id("title")} name="title" maxLength={200} autoComplete="organization-title" />
        </Field>
      )}
      {form.ask_phone && (
        <Field label="Phone">
          <input id={id("phone")} name="phone" type="tel" maxLength={50} autoComplete="tel" />
        </Field>
      )}
      {form.ask_message && (
        <Field label="How can we help?">
          <textarea id={id("message")} name="message" rows={3} maxLength={5000} />
        </Field>
      )}
      {/* A trap for bots: people and screen readers never reach it. */}
      <div className="trap" aria-hidden="true">
        <input name="fax" tabIndex={-1} autoComplete="off" aria-label="Leave this empty" />
      </div>
      {props.error && (
        <p className="form-error" role="alert">
          {props.error}
        </p>
      )}
      <button type={preview ? "button" : "submit"} className="primary" disabled={props.pending}>
        {form.button_label || "Send"}
      </button>
    </form>
  );
}
