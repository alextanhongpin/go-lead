import { useQuery } from "@tanstack/react-query";
import { useDeferredValue, useState } from "react";
import { useNavigate } from "react-router";
import { api } from "./api/client";
import { statusLabel } from "./lib/format";
import { Dialog, Score } from "./ui";

/** Jumps to any lead from any page. */
export function Finder({ onClose, onNew }: { onClose: () => void; onNew: () => void }) {
  const [text, setText] = useState("");
  const [active, setActive] = useState(0);
  const q = useDeferredValue(text.trim());
  const navigate = useNavigate();
  const { data, isFetching } = useQuery({
    queryKey: ["leads", "find", q],
    queryFn: () => api.leads({ q, sort: q ? "score" : "recent", limit: 8 }),
    placeholderData: (old) => old,
  });
  const leads = data?.data ?? [];

  const open = (id: number) => {
    onClose();
    navigate(`?lead=${id}`);
  };

  return (
    <Dialog title="Find a lead" onClose={onClose}>
      <input
        id="find"
        type="search"
        autoFocus
        placeholder="Name, email or company"
        aria-label="Name, email or company"
        role="combobox"
        aria-expanded={leads.length > 0}
        aria-controls="find-results"
        aria-activedescendant={leads[active] ? `find-${leads[active].id}` : undefined}
        value={text}
        onChange={(e) => {
          setText(e.target.value);
          setActive(0);
        }}
        onKeyDown={(e) => {
          if (e.key === "ArrowDown" || e.key === "ArrowUp") {
            e.preventDefault();
            const step = e.key === "ArrowDown" ? 1 : -1;
            setActive((a) => Math.max(0, Math.min(leads.length - 1, a + step)));
          }
          const lead = leads[active];
          // Wait for results that match what is typed.
          if (e.key === "Enter" && lead && q === text.trim() && !isFetching) open(lead.id);
        }}
      />
      <ul id="find-results" className="results" role="listbox" aria-label="Leads">
        {leads.map((l, i) => (
          <li key={l.id} id={`find-${l.id}`} role="option" aria-selected={i === active} onClick={() => open(l.id)} onMouseMove={() => setActive(i)}>
            <span>
              <b>{l.name}</b>
              <small>{[l.company, statusLabel(l.status)].filter(Boolean).join(", ")}</small>
            </span>
            <Score value={l.score} />
          </li>
        ))}
      </ul>
      {data && leads.length === 0 && (
        <div className="empty">
          <p>{q ? `No lead matches “${q}”.` : "You have no leads yet."}</p>
          <button type="button" onClick={onNew}>
            Add a lead
          </button>
        </div>
      )}
    </Dialog>
  );
}
