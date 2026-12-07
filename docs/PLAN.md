# Plan F2a (`router/security`): `Policy.AllowBlobMedia()`

## Ecosystem search
- `webtyp/router/security/security.go` ya tiene `Policy.AllowBlobWorkers()` como permiso opt-in en CSP; el valor cero mantiene `blob:` cerrado por defecto.
- **Decisión:** extender `security.Policy` con `AllowBlobMedia()` (D4 de `VIEW_AND_PRINT_MASTER_PLAN.md`).

## Puerta de diseño (`api-design`)
1. **Prior art:** W3C CSP3 (mínimo privilegio por directiva `frame-src`, `img-src`, `media-src`), mismo patrón que `AllowBlobWorkers()`.
2. **Novice-name test:** `Policy.AllowBlobMedia()` — verbo + objeto claro, paralelo a `AllowBlobWorkers()`.
3. **Complexity ledger:** +1 método en `Policy`, +0 caminos paralelos; apps sin visor/impresión mantienen la CSP por defecto intacta.
4. **Where:** `webtyp/router/security/security.go` (consumido por `webtyp/server/httpd/csp.go` vía `csp.json` emitido por `webtyp/sitec`).
5. **What it deletes:** nada (capacidad nueva opt-in).

## Verificación
- `gotest` en `webtyp/router`.
