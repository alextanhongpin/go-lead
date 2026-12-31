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
| `src/ui.tsx`, `src/lib/` | Shared components; CSV and formatting functions, with tests |

## Interface

- [`web.go:Handler`] `func Handler() (http.Handler, error)`: serves the build. A path that is not a file gets `index.html`, because the frontend does its own routing.
- Pages: `/` (today), `/leads`, `/pipeline`, `/forms`, `/forms/{id}`, `/import`, and the public `/f/{slug}`. `?lead={id}` opens a lead over any page, and the filters of `/leads` are in its URL.
- `/f/{slug}` asks visitors to pick a service if the form has any; `?service=Branding` selects one at first.
- `/f/{slug}?campaign=x` (or `utm_campaign`) records where a visitor came from.
- Shortcuts: `Ctrl/⌘ K` find, `N` new lead, `/` search in Leads, `1`-`5` pages, `Ctrl/⌘ Enter` log an entry.

## Invariants

- [`web.go`] Only `/f/` may be framed by other sites (`frame-ancestors`), so that forms can be embedded and the signed-in app cannot be clickjacked. Scripts and connections are limited to the same origin.
- [`web.go`] Without a build, pages answer 404 with a hint. `dist/.gitkeep` is committed so that the package compiles; Vite copies it from `public/`.
- [`src/api/client.ts`] The access token is in `localStorage`. A 401 on a signed-in request ends the session; there is no refresh token.
- [`src/pages/public-form.tsx`] Loads its form once per visit, because every request counts as a view.
- [`src/styles.css`] Colours are `light-dark()` tokens; the chart colours were checked for contrast and colour blindness on both surfaces.

## Side Effects

- None on the server. The browser stores the token.

## Verification

- `make web-test`, `make web` (type-checks, then builds) and `go test ./web`
- Development: `make run` in one terminal and `make web-dev` in another, then open http://localhost:5173
