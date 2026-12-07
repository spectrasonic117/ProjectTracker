# Wails desktop migration
Branch: `wails`. Delivery: local work units; `ask-on-risk` if publishing is requested. Forecast: more than 400 authored lines, with the data layer and desktop cutover kept in separate commits.

## Specs

- S1 — «crea una rama llamada `wails`»
- S2 — «reescribiremos el proyeto de rust a go usando `Wails V3` por lo tanto, tenemos que quitar todo de rust y tauri para que funcione con Wails»
- S3 — «al final debe de salir una app usable, revisa cuidadosamente todo para que funcione correctamente»

## Tasks

- T1 — S2–S3 — Port and test PostgreSQL persistence in Go, preserving v2 and legacy v1 data — inline — blocked on external verification — commit: `433272e` — Risk: item 1 (database migration and transactional writes).
- T2 — S1–S3 — Integrate Wails runtime, native dialogs and packaging; remove the former native stack; verify desktop and web — inline — blocked on native review scope — commit: `62f465b` — Risk: item 5 (desktop build and runtime dependencies).

## Log

- L1 — crea una rama llamada `wails` donde reescribiremos el proyeto de rust a go usando `Wails V3` por lo tanto, tenemos que quitar todo de rust y tauri para que funcione con Wails, al final debe de salir una app usable, revisa cuidadosamente todo para que funcione correctamente
- L2 — `wails` created from clean `master`. Existing browser data and JSON format stay unchanged. Transfer previous desktop-only data via the existing JSON export/import, without modifying the previous installation or accessing its private data. Keep the PostgreSQL schema and verify migration against a disposable database.
- L3 — T1 RED: missing Go Store; GREEN: local PostgreSQL 17 integration tests passed (ordered data, invalid-write rollback, v1 preservation, archive conflict rollback). Independent verifier exhausted isolated setup with zero probes. Native assessment: `high`, `high_risk`; consent granted, but provider refused the refuter submission without approval (`review-748656e1fbcc2f2b`), no automatic retry. T2 proceeds independently.
- L4 — T2 removed the old source, lockfiles and build configuration. Native embed regression RED: all `/_astro/` requests returned HTTP 404; GREEN after `all:dist`, with all entrypoints returning 200 and the packaged desktop board visibly rendered. App bundle, ad hoc signature, Bun typecheck, Go suite and vet passed. Independent verifier ran the asset test and found no T2 blocker. Browser smoke created a card and found it after reload. GUI input needs macOS Accessibility permission; native interactive dialogs not exercised.
- L5 — Isolated macOS webview smoke passed React hydration, Wails-to-Go Ping against disposable PostgreSQL, and the real app's localStorage write. T2 native review stopped at `lens_context_budget_exceeded` before granting authority, with no retry for this exact candidate. It requires smaller work-unit commits; no branch history was rewritten. Windows/Linux and a live Neon account were not tested. No remote delivery.
