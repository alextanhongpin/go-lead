# web

## Overview

The Leadline frontend, and Go package `web` (`web.go`), which embeds its build (`dist/`) and serves it. React and TypeScript, built by Vite; plain CSS in `src/styles.css`. It talks to the backend only through the HTTP API.

| Path | Holds |
|---|---|
| `src/api/schema.gen.ts` | Types generated from `api/gen/openapi.json` (`make web-types`); never hand-edit |
| `src/api/client.ts` | The API client and the session |
| `src/data.ts` | Queries and mutations that several pages share |
| `src/app.tsx` | Routes, navigation, keyboard shortcuts |
| `src/pages/` | One file per page |
| `src/lead-drawer.tsx`, `src/finder.tsx`, `src/new-lead.tsx` | Dialogs that open over any page |
| `src/form-view.tsx` | A capture form, for visitors and for the editor's preview |
| `src/webmcp.ts` | Registers tools with the browser; the only file that knows the WebMCP API |
| `src/agent-tools.ts` | The tools that agents can call |
| `src/ui.tsx`, `src/lib/` | Shared components; CSV, formatting and advice functions, with tests |

## Interface

- [`web.go:Handler`] `func Handler() (http.Handler, error)`: serves the build. A path that is not a file gets `index.html`, because the frontend does its own routing.
- Pages: `/` (today), `/leads`, `/pipeline`, `/forms`, `/forms/{id}`, `/import`, `/guide` (how to get more leads), `/guide/tutorial`, and the public `/f/{slug}`. `?lead={id}` opens a lead over any page, and the filters of `/leads` are in its URL.
- `/f/{slug}` asks visitors to pick a service if the form has any; `?service=Branding` selects one at first.
- `/f/{slug}?campaign=x` (or `utm_campaign`) records where a visitor came from.
- Shortcuts: `Ctrl/⌘ K` find, `N` new lead, `/` search in Leads, `1`-`6` pages, `Ctrl/⌘ Enter` log an entry.

### Agent tools

[WebMCP](https://github.com/webmachinelearning/webmcp) is a draft, so browsers have it off or not at all. The page registers its tools with `window.toolManager` (the spec) or else `document.modelContext` (Chromium 159; turn on `chrome://flags/#enable-webmcp-testing`). Without either, nothing changes. It needs HTTPS or localhost.

| Where | Tools |
|---|---|
| Signed in | `find_leads`, `get_lead`, `get_pipeline_summary`, `list_forms`, `show_lead` read; `add_lead`, `update_lead`, `log_activity` change data |
| `/f/{slug}` | `request_service`, or `send_form` if the form has no services |

## Invariants

- [`src/agent-tools.ts`] An agent acts with the user's session, so the server allows it what it allows the user, and the history does not say that an agent did it. The app shows a message for every change. No tool deletes, exports or publishes; `request_service` and `send_form` are marked consequential, so that the agent asks first.
- [`src/agent-tools.ts`] Input is untrusted: only known fields are sent on, and the server validates them. Output is marked untrusted, because visitors write parts of it.
- [`src/webmcp.ts`] A failed call returns `{ error }` and does not throw, because Chromium hides the message of an exception from the agent.
- [`src/webmcp.ts`] Tools end with the page that offers them: signing out removes the owner's. A form embedded in another site offers its tool only if that site and the browser allow it.
- [`web.go`] Only `/f/` may be framed by other sites (`frame-ancestors`), so that forms can be embedded and the signed-in app cannot be clickjacked. Scripts and connections are limited to the same origin.
- [`web.go`] Without a build, pages answer 404 with a hint. `dist/.gitkeep` is committed so that the package compiles; Vite copies it from `public/`.
- [`src/api/client.ts`] The access token is in `localStorage`. A 401 on a signed-in request ends the session; there is no refresh token.
- [`src/pages/public-form.tsx`] Loads its form once per visit, because every request counts as a view.
- [`src/pages/guide.tsx`] Describes what the app does: change it when that changes. It quotes no statistics, and links to sources. The readings beside the tips and the ticks in the tutorial come from the user's own stats and forms (`src/lib/advice.ts`).
- [`src/styles.css`] Colours are `light-dark()` tokens; the chart colours were checked for contrast and colour blindness on both surfaces.

## Side Effects

- None on the server. The browser stores the token.

## Verification

- `make web-test`, `make web` (type-checks, then builds) and `go test ./web`
- Development: `make run` in one terminal and `make web-dev` in another, then open http://localhost:5173
