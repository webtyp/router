---
PLAN: "feat!: router.FileSender for uploads, cookies out of router.Context, layoutscan teaches the sides rule"
---

> Read AGENTS.md at the repo root before any change.
> Parked: `docs/PLAN.md` (F2a, `Policy.AllowBlobMedia`) runs first; this file becomes `docs/PLAN.md` after it.
> Moved here when ARCHITECTURE_MASTER_PLAN and BUILD_DESTINATIONS_MASTER_PLAN closed (2026-12-07). Decided by the owner;
> each new or changed export still needs its `## Design gate` (**api-design**) before code.

## Decisions to build

| # | Decision (master id) | Sites |
|---|---|---|
| 1 | **D86 (P74-B):** the browser uploads a file through a separate interface in the root of `router`: `FileSender{ SendFile(op Operation, fields model.Encodable, file []byte, into model.Decodable, done func(error)) }`. `rpc` implements it (query = fields, body = the raw file) and so does the `crud` loopback (`RawQuery`/`Body`); the file field of `form` asks for it by type assertion and, without it, says "this transport does not upload files" | `router`, then `rpc`, `crud`, then the upload widget of `form` (FILE_UPLOAD_DESIGN plan 7) |
| 2 | **D88 (P69-A):** cookies leave the shared contract: `router.Context` loses `SetCookie`/`Cookie`; `Cookie`, `SameSite` and `Cookies{ SetCookie(Cookie); Cookie(name string) (Cookie, bool) }` live in `router/backend`; `server/httpd` and `cloudflare/edge` implement it; `auth/session/cookie`, `auth/oauth2` and `iam/client` ask `ctx.(backend.Cookies)` and answer `ErrNoCookies` without it; the `crud` loopback deletes its empty cookie methods; `router/mock` implements it for tests | `router` (`router.go`, `mock/context.go`, `tests/router_test.go`), then `server`, `cloudflare`, `auth`, `crud`, `iam` |
| 3 | **BUILD D21 cleanup:** `layoutscan/layoutscan.go:200,224,227` still tells apps to create `server.go` `!browser` and `browser.go` `browser`. Replace with the sides rule of **project-layout** (shared root, `backend/`, `frontend/` only for `syscall/js`, no tag) and update its only consumer, `veltylabs/mjosefa-cms/tests/layout_test.go` | `router/layoutscan`, `mjosefa-cms` |
