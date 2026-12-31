import { useMutation } from "@tanstack/react-query";
import { Download, Plus, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Link, useOutletContext, useSearchParams } from "react-router";
import { api, type LeadQuery } from "../api/client";
import type { ShellContext } from "../app";
import { useForms, useLeads, useUpdateLead } from "../data";
import { ago, daysFromNow, daysUntil, dueLabel, formatValue, SOURCES, STATUSES, sourceLabel, statusLabel } from "../lib/format";
import { LoadError, Score, StatusSelect, useToast } from "../ui";

const FILTERS = ["q", "status", "source", "form_id", "due_by"] as const;

export function LeadsPage() {
  const { newLead } = useOutletContext<ShellContext>();
  const [params, setParams] = useSearchParams();
  const forms = useForms();
  const update = useUpdateLead();
  const toast = useToast();

  // The filters live in the URL, so a view can be bookmarked and Back works.
  const query: LeadQuery = { sort: (params.get("sort") as LeadQuery["sort"]) ?? "recent" };
  for (const key of FILTERS) query[key] = params.get(key) ?? undefined;
  const filtered = FILTERS.some((key) => query[key]);
  const set = (key: string, value: string) =>
    setParams(
      (p) => {
        if (value) p.set(key, value);
        else p.delete(key);
        return p;
      },
      { replace: true },
    );

  const leads = useLeads({ ...query, limit: 50 });
  const rows = leads.data?.pages.flatMap((p) => p.data) ?? [];

  const download = useMutation({
    mutationFn: () => api.exportLeads(query),
    onSuccess: (blob) => {
      const url = URL.createObjectURL(blob);
      const a = Object.assign(document.createElement("a"), { href: url, download: `leads-${daysFromNow(0)}.csv` });
      a.click();
      URL.revokeObjectURL(url);
    },
    onError: (e) => toast(e.message, "error"),
  });

  const open = (id: number) => {
    const p = new URLSearchParams(params);
    p.set("lead", String(id));
    return `?${p}`;
  };

  return (
    <>
      <header className="page-head">
        <h1>Leads</h1>
        <button type="button" onClick={() => download.mutate()} disabled={download.isPending || rows.length === 0}>
          <Download size={17} /> Export {filtered ? "these" : "all"}
        </button>
        <button type="button" className="primary" onClick={newLead}>
          <Plus size={18} /> Add lead
        </button>
      </header>

      <div className="filters">
        <SearchBox value={query.q ?? ""} onChange={(q) => set("q", q)} />
        <select id="filter-status" aria-label="Stage" value={query.status ?? ""} onChange={(e) => set("status", e.target.value)}>
          <option value="">Every stage</option>
          {STATUSES.map((s) => (
            <option key={s.id} value={s.id}>
              {s.label}
            </option>
          ))}
        </select>
        <select id="filter-source" aria-label="Source" value={query.source ?? ""} onChange={(e) => set("source", e.target.value)}>
          <option value="">Every source</option>
          {SOURCES.map((s) => (
            <option key={s.id} value={s.id}>
              {s.label}
            </option>
          ))}
        </select>
        {(forms.data?.length ?? 0) > 0 && (
          <select id="filter-form" aria-label="Form" value={query.form_id ?? ""} onChange={(e) => set("form_id", e.target.value)}>
            <option value="">Every form</option>
            {forms.data?.map((f) => (
              <option key={f.id} value={f.id}>
                {f.name}
              </option>
            ))}
          </select>
        )}
        <label className="toggle">
          <input id="filter-due" type="checkbox" checked={Boolean(query.due_by)} onChange={(e) => set("due_by", e.target.checked ? daysFromNow(0) : "")} />
          Due now
        </label>
        <select id="sort" aria-label="Sort" value={query.sort} onChange={(e) => set("sort", e.target.value)}>
          <option value="recent">Newest first</option>
          <option value="score">Best score first</option>
          <option value="due">Oldest follow-up first</option>
        </select>
        {filtered && (
          <button type="button" className="quiet" onClick={() => setParams({ sort: query.sort ?? "recent" }, { replace: true })}>
            <X size={16} /> Clear
          </button>
        )}
      </div>

      {leads.error && <LoadError error={leads.error} retry={() => leads.refetch()} />}
      {leads.data && rows.length === 0 && (
        <div className="empty">
          <p>{filtered ? "No lead matches these filters." : "You have no leads yet."}</p>
          {!filtered && <Link to="/import">Import a CSV</Link>}
        </div>
      )}
      {rows.length > 0 && (
        <div className={leads.isPlaceholderData ? "table stale" : "table"}>
          <table>
            <thead>
              <tr>
                <th>Lead</th>
                <th>Score</th>
                <th>Stage</th>
                <th className="num">Value</th>
                <th>Follow up</th>
                <th>Source</th>
                <th>Added</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((l) => (
                <tr key={l.id}>
                  <td>
                    <Link to={open(l.id)} className="who">
                      <b>{l.name}</b>
                      <small>{[l.title, l.company].filter(Boolean).join(", ") || l.email}</small>
                    </Link>
                  </td>
                  <td>
                    <Score value={l.score} />
                  </td>
                  <td>
                    <StatusSelect
                      label={`Stage of ${l.name}`}
                      value={l.status}
                      onChange={(status) => update.mutate({ id: l.id, patch: { status }, done: `${l.name} moved to ${statusLabel(status)}` })}
                    />
                  </td>
                  <td className="num">{l.value ? formatValue(l.value) : "–"}</td>
                  <td>
                    {l.follow_up_on ? (
                      <span className={daysUntil(l.follow_up_on) < 0 && l.status !== "won" && l.status !== "lost" ? "when late" : "when"}>{dueLabel(l.follow_up_on)}</span>
                    ) : (
                      "–"
                    )}
                  </td>
                  <td>
                    {sourceLabel(l.source)}
                    {l.service && <small className="service">{l.service}</small>}
                  </td>
                  <td>{ago(l.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {leads.hasNextPage && (
        <button type="button" className="more" disabled={leads.isFetchingNextPage} onClick={() => leads.fetchNextPage()}>
          Show more
        </button>
      )}
    </>
  );
}

/** Searches 250 ms after the last key. Press / to get here. */
function SearchBox({ value, onChange }: { value: string; onChange: (q: string) => void }) {
  const [text, setText] = useState(value);
  const input = useRef<HTMLInputElement>(null);
  const latest = useRef(onChange);
  latest.current = onChange;
  // Clear filters and the Back button change the value from outside.
  useEffect(() => setText(value), [value]);
  useEffect(() => {
    if (text === value) return;
    const t = setTimeout(() => latest.current(text), 250);
    return () => clearTimeout(t);
  }, [text, value]);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = e.target instanceof HTMLElement && e.target.closest("input, textarea, select");
      if (e.key !== "/" || typing || document.querySelector("dialog[open]")) return;
      e.preventDefault();
      input.current?.focus();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
  return (
    <input
      ref={input}
      id="search"
      type="search"
      aria-label="Search leads"
      placeholder="Search name, email, service ( / )"
      value={text}
      onChange={(e) => setText(e.target.value)}
    />
  );
}
