import { Check, Plus } from "lucide-react";
import { useState } from "react";
import { Link, useOutletContext } from "react-router";
import type { Lead, LeadStats } from "../api/client";
import type { ShellContext } from "../app";
import { useLeads, useStats, useUpdateLead } from "../data";
import { ago, daysFromNow, daysUntil, dueLabel, formatValue, localDate, plural, shortDate, sourceLabel, statusLabel } from "../lib/format";
import { LoadError, Score } from "../ui";

export function TodayPage() {
  const { newLead } = useOutletContext<ShellContext>();
  const stats = useStats();
  const due = useLeads({ due_by: daysFromNow(0), sort: "due", limit: 8 });
  const fresh = useLeads({ status: "new", sort: "score", limit: 8 });

  if (stats.error) return <LoadError error={stats.error} retry={() => stats.refetch()} />;
  if (!stats.data) return <p className="loading">Loading…</p>;
  const s = stats.data;
  const total = s.statuses.reduce((n, x) => n + x.leads, 0);
  if (total === 0) return <Welcome newLead={newLead} />;

  const waiting = s.statuses.find((x) => x.status === "new")?.leads ?? 0;
  const dueLeads = due.data?.pages.flatMap((p) => p.data) ?? [];
  const freshLeads = fresh.data?.pages.flatMap((p) => p.data) ?? [];

  return (
    <>
      <header className="page-head">
        <h1>{headline(s, waiting)}</h1>
        <button type="button" className="primary" onClick={newLead}>
          <Plus size={18} /> Add lead
        </button>
      </header>

      <Pipeline stats={s} />

      <div className="two">
        <section>
          <h2>Follow up now</h2>
          {due.data && dueLeads.length === 0 ? (
            <p className="quiet-note">Nothing is due. Set a follow-up date on a lead and it will show up here.</p>
          ) : (
            <ul className="queue">
              {dueLeads.map((l) => (
                <DueRow key={l.id} lead={l} />
              ))}
            </ul>
          )}
          {s.due > dueLeads.length && <Link to={`/leads?sort=due&due_by=${daysFromNow(0)}`}>See all {s.due}</Link>}
        </section>
        <section>
          <h2>New, best first</h2>
          {fresh.data && freshLeads.length === 0 ? (
            <p className="quiet-note">You have been in touch with every lead.</p>
          ) : (
            <ul className="queue">
              {freshLeads.map((l) => (
                <li key={l.id}>
                  <LeadLink lead={l} note={[l.service, `added ${ago(l.created_at)}`].filter(Boolean).join(", ")} />
                  <Score value={l.score} />
                </li>
              ))}
            </ul>
          )}
          {waiting > freshLeads.length && <Link to="/leads?status=new&sort=score">See all {waiting}</Link>}
        </section>
      </div>

      <div className="two">
        <NewLeads days={s.days} />
        <Sources stats={s} total={total} />
      </div>
    </>
  );
}

function headline(s: LeadStats, waiting: number): string {
  if (s.due > 0) {
    const late = s.overdue > 0 ? `, ${s.overdue === s.due ? "all" : s.overdue} late` : "";
    return `${plural(s.due, "follow-up")} due${late}`;
  }
  if (waiting > 0) return `${plural(waiting, "new lead")} to contact`;
  return "You're all caught up";
}

function LeadLink({ lead, note }: { lead: Lead; note: string }) {
  return (
    <Link to={`?lead=${lead.id}`} className="who">
      <b>{lead.name}</b>
      <small>{[lead.company, note].filter(Boolean).join(", ")}</small>
    </Link>
  );
}

function DueRow({ lead }: { lead: Lead }) {
  const update = useUpdateLead();
  const plan = (date: string, done: string) => update.mutate({ id: lead.id, patch: { follow_up_on: date }, done });
  return (
    <li>
      <LeadLink lead={lead} note={statusLabel(lead.status)} />
      <span className={daysUntil(lead.follow_up_on) < 0 ? "when late" : "when"}>{dueLabel(lead.follow_up_on)}</span>
      <button type="button" disabled={update.isPending} onClick={() => plan(daysFromNow(3), `${lead.name} moved 3 days on`)} aria-label={`Follow up with ${lead.name} in 3 days`}>
        +3 days
      </button>
      <button type="button" className="icon" disabled={update.isPending} onClick={() => plan("", "Follow-up done")} aria-label={`Mark the follow-up with ${lead.name} done`} title="Done">
        <Check size={18} />
      </button>
    </li>
  );
}

/**
 * The pipeline as a line of soundings: each stage's water is as deep as it has
 * leads. Every number is printed, so there is no tooltip.
 */
function Pipeline({ stats }: { stats: LeadStats }) {
  const stages = stats.statuses.filter((s) => s.status !== "lost");
  const deepest = Math.max(1, ...stages.map((s) => s.leads));
  const open = stages.filter((s) => s.status !== "won").reduce((n, s) => n + s.value, 0);
  const lost = stats.statuses.find((s) => s.status === "lost")?.leads ?? 0;
  return (
    <section className="soundings" aria-labelledby="pipeline-title">
      <header>
        <h2 id="pipeline-title">Pipeline depth</h2>
        <p>
          {formatValue(open)} in open deals, {plural(lost, "lead")} lost
        </p>
      </header>
      <ol>
        {stages.map((s) => (
          <li key={s.status}>
            <Link to={`/leads?status=${s.status}&sort=score`} aria-label={`${statusLabel(s.status)}: ${plural(s.leads, "lead")}, value ${formatValue(s.value)}`}>
              <span className="stage">{statusLabel(s.status)}</span>
              <span className="bed">
                <span className="depth" style={{ height: `${(s.leads / deepest) * 70}%` }} />
                <span className="reading">
                  <b>{s.leads}</b>
                  <small>{formatValue(s.value)}</small>
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ol>
    </section>
  );
}

function NewLeads({ days }: { days: LeadStats["days"] }) {
  const [active, setActive] = useState<number | null>(null);
  const max = Math.max(1, ...days.map((d) => d.leads));
  const total = days.reduce((n, d) => n + d.leads, 0);
  const shown = active === null ? undefined : days[active];
  const label = (day: string) => shortDate(localDate(day));
  return (
    <section>
      <h2>{plural(total, "new lead")} in 30 days</h2>
      <p className="readout" aria-live="polite">
        {shown ? (
          <>
            <b>{shown.leads}</b> on {label(shown.day)}
          </>
        ) : (
          <>Busiest day: {total === 0 ? 0 : max}</>
        )}
      </p>
      <div className="columns" role="group" aria-label="New leads per day" onPointerLeave={() => setActive(null)}>
        {days.map((d, i) => (
          <button
            type="button"
            key={d.day}
            tabIndex={i === (active ?? days.length - 1) ? 0 : -1}
            aria-label={`${label(d.day)}: ${plural(d.leads, "lead")}`}
            className={i === active ? "active" : ""}
            onPointerEnter={() => setActive(i)}
            onFocus={() => setActive(i)}
            onBlur={() => setActive(null)}
            onKeyDown={(e) => {
              const step = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
              const next = e.currentTarget.parentElement?.children[i + step];
              if (step && next instanceof HTMLElement) next.focus();
            }}
          >
            <i style={{ height: `${(d.leads / max) * 100}%` }} />
          </button>
        ))}
      </div>
      <p className="axis">
        <span>{label(days[0]?.day ?? "")}</span>
        <span>Today</span>
      </p>
    </section>
  );
}

function Sources({ stats, total }: { stats: LeadStats; total: number }) {
  const max = Math.max(1, ...stats.sources.map((s) => s.leads));
  const best = stats.sources[0];
  return (
    <section>
      <h2>{best ? `Top source: ${sourceLabel(best.source)}, ${Math.round((best.leads / total) * 100)}% of leads` : "Sources"}</h2>
      <table className="sources">
        <thead>
          <tr>
            <th>Source</th>
            <th>Leads</th>
            <th>Won</th>
          </tr>
        </thead>
        <tbody>
          {stats.sources.map((s) => (
            <tr key={s.source}>
              <th scope="row">
                <Link to={`/leads?source=${s.source}`}>{sourceLabel(s.source)}</Link>
              </th>
              <td>
                <span className="bar">
                  <i style={{ width: `${(s.leads / max) * 80}%` }} />
                  {s.leads}
                </span>
              </td>
              <td>{s.won}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function Welcome({ newLead }: { newLead: () => void }) {
  return (
    <div className="welcome">
      <h1>Bring in your first leads</h1>
      <p>
        New here? <Link to="/guide/tutorial">Follow the tutorial</Link>, from the first request to the first customer.
      </p>
      <ol>
        <li>
          <h2>Publish a request page</h2>
          <p>People pick a service and leave their details. Every request becomes a scored lead.</p>
          <Link className="button primary" to="/forms/new?type=request">
            Make a page
          </Link>
        </li>
        <li>
          <h2>Import a spreadsheet</h2>
          <p>Upload a CSV and match its columns. Duplicates are skipped.</p>
          <Link className="button" to="/import">
            Import a CSV
          </Link>
        </li>
        <li>
          <h2>Add one by hand</h2>
          <p>For the business card in your pocket. Press N from any page.</p>
          <button type="button" onClick={newLead}>
            Add a lead
          </button>
        </li>
      </ol>
    </div>
  );
}
