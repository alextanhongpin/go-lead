import { CircleAlert, CircleCheck, X } from "lucide-react";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import type { LeadStatus } from "./api/client";
import { STATUSES } from "./lib/format";

type Toast = { id: number; text: string; kind: "ok" | "error" };
const ToastContext = createContext<(text: string, kind?: Toast["kind"]) => void>(() => {});
export const useToast = () => useContext(ToastContext);

let nextToast = 1;

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const host = useRef<HTMLDivElement>(null);
  const push = useCallback((text: string, kind: Toast["kind"] = "ok") => {
    const id = nextToast++;
    setToasts((t) => [...t.slice(-2), { id, text, kind }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), kind === "error" ? 7000 : 3000);
  }, []);
  // A modal dialog sits in the top layer; a popover is the only way above it.
  useEffect(() => {
    const el = host.current;
    if (!el) return;
    if (el.matches(":popover-open")) el.hidePopover();
    if (toasts.length) el.showPopover();
  }, [toasts]);
  return (
    <ToastContext value={push}>
      {children}
      <div ref={host} popover="manual" className="toasts" role="status">
        {toasts.map((t) => (
          <p key={t.id} className={`toast ${t.kind}`}>
            {t.kind === "ok" ? <CircleCheck size={18} /> : <CircleAlert size={18} />}
            {t.text}
          </p>
        ))}
      </div>
    </ToastContext>
  );
}

/** A native modal dialog: it traps focus, closes on Escape and restores focus. */
export function Dialog(props: { title: string; side?: boolean; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null);
  const title = useId();
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) d.showModal();
    return () => d?.close();
  }, []);
  return (
    <dialog
      ref={ref}
      className={props.side ? "dialog side" : "dialog"}
      aria-labelledby={title}
      onCancel={(e) => {
        e.preventDefault();
        props.onClose();
      }}
      // mousedown, so that dragging a text selection out of the dialog keeps it open.
      onMouseDown={(e) => e.target === e.currentTarget && props.onClose()}
    >
      <div className="dialog-body">
        <header>
          <h2 id={title}>{props.title}</h2>
          <button type="button" className="icon" aria-label="Close" onClick={props.onClose}>
            <X size={20} />
          </button>
        </header>
        {props.children}
      </div>
    </dialog>
  );
}

export function Field(props: { label: string; hint?: string; wide?: boolean; children: ReactNode }) {
  return (
    <label className={props.wide ? "field wide" : "field"}>
      <span>{props.label}</span>
      {props.children}
      {props.hint && <small>{props.hint}</small>}
    </label>
  );
}

export function Score({ value }: { value: number }) {
  return (
    <span className="score" title={`Score ${value} of 100`}>
      <b>{value}</b>
      <i aria-hidden="true">
        <i style={{ width: `${value}%` }} />
      </i>
    </span>
  );
}

export function StatusSelect(props: { value: LeadStatus; label: string; onChange: (s: LeadStatus) => void }) {
  return (
    <select
      className={`status ${props.value}`}
      aria-label={props.label}
      value={props.value}
      onChange={(e) => props.onChange(e.target.value as LeadStatus)}
    >
      {STATUSES.map((s) => (
        <option key={s.id} value={s.id}>
          {s.label}
        </option>
      ))}
    </select>
  );
}

/** Deleting takes a second press, so there is no extra dialog. */
export function ConfirmButton(props: { label: string; confirm: string; onConfirm: () => void }) {
  const [armed, setArmed] = useState(false);
  return (
    <button
      type="button"
      className={armed ? "danger" : "quiet"}
      onBlur={() => setArmed(false)}
      onClick={() => (armed ? props.onConfirm() : setArmed(true))}
    >
      {armed ? props.confirm : props.label}
    </button>
  );
}

export function LoadError({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <div className="empty" role="alert">
      <p>{error.message}</p>
      <button type="button" onClick={retry}>
        Try again
      </button>
    </div>
  );
}
