import { useQueryClient } from "@tanstack/react-query";
import { Columns3, Compass, FileUp, ListFilter, LogOut, Search, SquarePen, Sun } from "lucide-react";
import { lazy, Suspense, useEffect, useState } from "react";
import { NavLink, Outlet, Route, Routes, useNavigate, useSearchParams } from "react-router";
import { session } from "./api/client";
import { ownerTools } from "./agent-tools";
import { useMe, useRefreshLeads } from "./data";
import { Finder } from "./finder";
import { LeadDrawer } from "./lead-drawer";
import { NewLead } from "./new-lead";
import { AuthPage } from "./pages/auth";
import { LeadsPage } from "./pages/leads";
import { PublicFormPage } from "./pages/public-form";
import { TodayPage } from "./pages/today";
import { useToast } from "./ui";
import { useTools } from "./webmcp";

const PipelinePage = lazy(() => import("./pages/pipeline"));
const FormsPage = lazy(() => import("./pages/forms"));
const ImportPage = lazy(() => import("./pages/import"));
const GuidePage = lazy(() => import("./pages/guide"));
const TutorialPage = lazy(() => import("./pages/guide").then((m) => ({ default: m.TutorialPage })));

export function App() {
  return (
    <Routes>
      {/* Public, and often inside someone else's page: no session involved. */}
      <Route path="/f/:slug" element={<PublicFormPage />} />
      <Route path="*" element={<Private />} />
    </Routes>
  );
}

function Private() {
  const [signedIn, setSignedIn] = useState(() => session.token !== null);
  const client = useQueryClient();
  useEffect(() => {
    session.onEnd(() => {
      client.clear();
      setSignedIn(false);
    });
  }, [client]);

  if (!signedIn) return <AuthPage onSignedIn={() => setSignedIn(true)} />;
  return (
    <Routes>
      <Route element={<Shell />}>
        <Route index element={<TodayPage />} />
        <Route path="leads" element={<LeadsPage />} />
        <Route path="pipeline" element={<PipelinePage />} />
        <Route path="forms/:id?" element={<FormsPage />} />
        <Route path="import" element={<ImportPage />} />
        <Route path="guide" element={<GuidePage />} />
        <Route path="guide/tutorial" element={<TutorialPage />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  );
}

const NAV = [
  { to: "/", label: "Today", icon: Sun },
  { to: "/leads", label: "Leads", icon: ListFilter },
  { to: "/pipeline", label: "Pipeline", icon: Columns3 },
  { to: "/forms", label: "Forms", icon: SquarePen },
  { to: "/import", label: "Import", icon: FileUp },
  { to: "/guide", label: "Guide", icon: Compass },
];

/** True while the user types somewhere or a dialog is open. */
function isBusy(target: EventTarget | null) {
  const typing = target instanceof HTMLElement && target.closest("input, textarea, select, [contenteditable]");
  return Boolean(typing || document.querySelector("dialog[open]"));
}

function Shell() {
  const [params, setParams] = useSearchParams();
  const [panel, setPanel] = useState<"find" | "new" | null>(null);
  const navigate = useNavigate();
  const me = useMe();
  const leadId = Number(params.get("lead")) || 0;
  const refresh = useRefreshLeads();
  const toast = useToast();

  useTools(
    "owner",
    ownerTools({
      changed: (message) => {
        toast(message);
        void refresh();
      },
      show: (id) => {
        setPanel(null);
        setParams((p) => {
          p.set("lead", String(id));
          return p;
        });
      },
    }),
  );

  const closeLead = () =>
    setParams(
      (p) => {
        p.delete("lead");
        return p;
      },
      { replace: true },
    );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        if (!document.querySelector("dialog[open]")) setPanel("find");
        return;
      }
      if (e.metaKey || e.ctrlKey || e.altKey || isBusy(e.target)) return;
      if (e.key === "n") {
        e.preventDefault();
        setPanel("new");
      }
      const page = NAV[Number(e.key) - 1];
      if (page) navigate(page.to);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [navigate]);

  return (
    <div className="shell">
      <a className="skip" href="#main">
        Skip to content
      </a>
      <aside className="rail">
        <p className="brand">
          <img src="/icon.svg" alt="" width="28" height="28" />
          Leadline
        </p>
        <button type="button" className="find" onClick={() => setPanel("find")}>
          <Search size={17} />
          <span>Find a lead</span>
          <kbd>⌘K</kbd>
        </button>
        <nav aria-label="Main">
          {NAV.map(({ to, label, icon: Icon }) => (
            <NavLink key={to} to={to} end={to === "/"}>
              <Icon size={19} />
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="account">
          <span>{me.data?.username}</span>
          <button type="button" className="icon" aria-label="Sign out" title="Sign out" onClick={() => session.end()}>
            <LogOut size={17} />
          </button>
        </div>
      </aside>
      <main id="main">
        <Suspense fallback={<p className="loading">Loading…</p>}>
          <Outlet context={{ newLead: () => setPanel("new") } satisfies ShellContext} />
        </Suspense>
      </main>
      {panel === "find" && <Finder onClose={() => setPanel(null)} onNew={() => setPanel("new")} />}
      {panel === "new" && <NewLead onClose={() => setPanel(null)} />}
      {leadId > 0 && !panel && <LeadDrawer key={leadId} id={leadId} onClose={closeLead} />}
    </div>
  );
}

export type ShellContext = { newLead: () => void };

function NotFound() {
  return (
    <div className="empty">
      <h1>This page doesn't exist</h1>
      <NavLink to="/">Go to Today</NavLink>
    </div>
  );
}
