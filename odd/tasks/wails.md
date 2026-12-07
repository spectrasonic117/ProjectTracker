# Wails desktop migration
Branch: `wails`. Delivery: local work units; `ask-on-risk` if publishing is requested. Forecast: more than 400 authored lines, with the data layer and desktop cutover kept in separate commits.

## Specs

- S1 — «crea una rama llamada `wails`»
- S2 — «reescribiremos el proyeto de rust a go usando `Wails V3` por lo tanto, tenemos que quitar todo de rust y tauri para que funcione con Wails»
- S3 — «al final debe de salir una app usable, revisa cuidadosamente todo para que funcione correctamente»

## Tasks

- T1 — S2–S3 — Port and test PostgreSQL persistence in Go, preserving v2 and legacy v1 data — inline — in progress — commit: pending — Risk: item 1 (database migration and transactional writes).
- T2 — S1–S3 — Integrate Wails runtime, native dialogs and packaging; remove the former native stack; verify desktop and web — inline — pending — commit: pending — Risk: item 5 (desktop build and runtime dependencies).

## Log

- L1 — crea una rama llamada `wails` donde reescribiremos el proyeto de rust a go usando `Wails V3` por lo tanto, tenemos que quitar todo de rust y tauri para que funcione con Wails, al final debe de salir una app usable, revisa cuidadosamente todo para que funcione correctamente
- L2 — `wails` created from clean `master`. Existing browser data and JSON format stay unchanged. Transfer previous desktop-only data via the existing JSON export/import, without modifying the previous installation or accessing its private data. Keep the PostgreSQL schema and verify migration against a disposable database.
