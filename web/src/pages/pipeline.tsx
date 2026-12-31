import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link } from "react-router";
import type { Lead, LeadList, LeadStats, LeadStatus } from "../api/client";
import { useLeads, useStats, useUpdateLead } from "../data";
import { daysUntil, dueLabel, formatValue, STATUSES, statusLabel } from "../lib/format";
import { LoadError, Score } from "../ui";

const boardQuery = (status: LeadStatus) => ({ status, sort: "score", limit: 30 }) as const;
type Pages = { pages: LeadList[]; pageParams: unknown[] };

export default function PipelinePage() {
  const stats = useStats();
  const update = useUpdateLead();
  const client = useQueryClient();
  const [dragged, setDragged] = useState<Lead | null>(null);

  const move = (lead: Lead, status: LeadStatus) => {
    if (lead.status === status) return;
    // Show the card in its new column at once. useUpdateLead refetches when the
    // request settles, which also undoes this if it failed.
    void client.cancelQueries({ queryKey: ["leads"] });
    const edit = (s: LeadStatus, fn: (leads: Lead[]) => Lead[]) =>
      client.setQueryData<Pages>(["leads", boardQuery(s)], (d) =>
        d && { ...d, pages: d.pages.map((p, i) => ({ ...p, data: i === 0 || s === lead.status ? fn(p.data) : p.data })) },
      );
    edit(lead.status, (leads) => leads.filter((l) => l.id !== lead.id));
    edit(status, (leads) => [{ ...lead, status }, ...leads].sort((a, b) => b.score - a.score));
    update.mutate({ id: lead.id, patch: { status }, done: `${lead.name} moved to ${statusLabel(status)}` });
  };

  return (
    <>
      <header className="page-head">
        <h1>Pipeline</h1>
        <p className="drag-hint">Drag a card to change its stage, or open it and pick one.</p>
        <p className="touch-hint">Open a card to change its stage.</p>
      </header>
      <div className="board">
        {STATUSES.map((s) => (
          <Column
            key={s.id}
            status={s.id}
            total={stats.data?.statuses.find((x) => x.status === s.id)}
            dragged={dragged}
            onDrag={setDragged}
            onDrop={(lead) => move(lead, s.id)}
          />
        ))}
      </div>
    </>
  );
}

function Column(props: {
  status: LeadStatus;
  total?: LeadStats["statuses"][number];
  dragged: Lead | null;
  onDrag: (lead: Lead | null) => void;
  onDrop: (lead: Lead) => void;
}) {
  const { status, dragged } = props;
  const leads = useLeads(boardQuery(status));
  const [over, setOver] = useState(false);
  const accepts = dragged !== null && dragged.status !== status;
  const cards = leads.data?.pages.flatMap((p) => p.data) ?? [];
  return (
    <section
      className={over && accepts ? "column over" : "column"}
      aria-labelledby={`column-${status}`}
      onDragOver={(e) => {
        if (!accepts) return;
        e.preventDefault();
        setOver(true);
      }}
      onDragLeave={(e) => !e.currentTarget.contains(e.relatedTarget as Node | null) && setOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setOver(false);
        if (dragged) props.onDrop(dragged);
      }}
    >
      <header>
        <h2 id={`column-${status}`}>{statusLabel(status)}</h2>
        {props.total && (
          <p>
            {props.total.leads}
            {props.total.value > 0 && `, ${formatValue(props.total.value)}`}
          </p>
        )}
      </header>
      {leads.error && <LoadError error={leads.error} retry={() => leads.refetch()} />}
      <ul>
        {cards.map((l) => (
          <li
            key={l.id}
            className={dragged?.id === l.id ? "card dragged" : "card"}
            draggable
            onDragStart={(e) => {
              e.dataTransfer.effectAllowed = "move";
              e.dataTransfer.setData("text/plain", l.name);
              props.onDrag(l);
            }}
            onDragEnd={() => props.onDrag(null)}
          >
            <Link to={`?lead=${l.id}`} className="who" draggable={false}>
              <b>{l.name}</b>
              <small>{l.company || l.email || "No company"}</small>
            </Link>
            <footer>
              <Score value={l.score} />
              {l.value > 0 && <span>{formatValue(l.value)}</span>}
              {l.follow_up_on && status !== "won" && status !== "lost" && (
                <span className={daysUntil(l.follow_up_on) < 0 ? "when late" : "when"}>{dueLabel(l.follow_up_on)}</span>
              )}
            </footer>
          </li>
        ))}
      </ul>
      {leads.hasNextPage && (
        <button type="button" className="quiet" disabled={leads.isFetchingNextPage} onClick={() => leads.fetchNextPage()}>
          Show more
        </button>
      )}
    </section>
  );
}
