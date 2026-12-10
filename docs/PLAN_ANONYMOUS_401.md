---
PLAN: "fix!: a caller with no identity on a protected route gets 401, not 403 (every transport)"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** this plan spans `router`, `server`, `cloudflare`, `layout`, `auth`, `dbsync` and the consumers
> whose tests assert the old status. Wire them with local `replace` (skill `codejob` «gopush and local `replace`»),
> mark the phase 🟢 local in the master when the delivery check passes, and stop. Never push, tag or publish.

# Anonymous = 401 (offline-first P2, answered A)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (P2 → A, D14). Runs **before** F2a: the F2a `auth`
plan's test `TestDevicePermit_RegisterNeedsASessionAndAKey` expects 401 for an anonymous register.

## Why

Today every transport answers **403** to a caller with no identity on a protected route
(`server/httpd/adapter.go:485` and `:499`, `cloudflare/edge/edge.go:503`, `router/backend/mock/router.go:243`), and
`router/conformance` demands it. 403 also means «I know who you are and you may not». `dbsync` cannot tell them apart:
it treats 403 as «the server refused the write», moves it to the tray and **undoes it on the device**. A write whose
signature the server cannot accept (permit expired, unsigned, account suspended) is then lost from the doctor's
screen. HTTP says the first case is **401** (RFC 9110 §15.5.2: no valid credentials); `dbsync` already retries 401
(`dbsync/sync.go`, `verdict`), so the write waits for a session or a permit.

Rule after this plan: **no identity → 401; identity without the permission → 403.** An anonymous 401 carries no
`WWW-Authenticate` header (a `Basic` challenge would open the browser's password dialog); the step-up challenge
(`router.ChallengeMFARequired`) stays only for a single-factor identity, as today.

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

Environment: `GOPRIVATE=webtyp.com/*,github.com/veltylabs/*`, `GOFLAGS=-mod=mod`. Never write a `go.sum` line by hand.

## Stage 1 — `router`: the contract and the mock

`conformance/conformance.go` — the five clauses that send `Anonymous` and expect 403 expect 401 (each `!= 403` →
`!= 401`, and its message says 401):

| Line | Function | New message |
|---|---|---|
| 417 | `guardedRejectsAnonymous` | `"a guarded route rejects an anonymous caller with 401, got %d"` |
| 458 | (Authenticated route, anonymous) | `"an Authenticated route still rejects an anonymous caller: got %d, want 401"` |
| 526 | (rejected request runs no middleware) | `"setup: expected the guarded route to reject an anonymous caller, got %d"` (text unchanged) |
| 704 | (guarded Operation route) | `"a guarded Operation route rejects an anonymous caller with 401, got %d"` |
| 962 | `mfaRouteRejectsAnonymousWithoutChallenge` | `"expected 401, got %d"` (it still checks `got.Challenge == ""`) |

Lines 445 (`guardedRejectsUnauthorized`) and 976 (`mfaRouteStillChecksPermission`) send an identity without the
permission: they **stay 403**. Rename the subtest at line 190 nothing (names say «rejects», not the code).

`backend/mock/router.go:243-246`:

```go
	if route.info.Access != model.AccessPublic && ctx.UserID() == "" {
		ctx.WriteStatus(401) // no identity; an identity without the permission is 403 below
		return
	}
```

`docs/ARCHITECTURE.md`: where it describes the gate, the rule in one line: «no identity → 401 (no challenge);
single-factor identity where a second factor is needed → 401 with `router.ChallengeMFARequired`; identity without
the permission → 403».

## Stage 2 — `server`: `httpd`

`httpd/adapter.go`, in the gate (`case model.AccessAuthenticated:` and `default:`), both blocks

```go
			if ctx.UserID() == "" {
				ctx.WriteStatus(http.StatusForbidden)
				ctx.Write([]byte(bodyForbidden))
				return
			}
```

become

```go
			if ctx.UserID() == "" {
				ctx.WriteStatus(http.StatusUnauthorized)
				ctx.Write([]byte(bodyUnauthorized))
				return
			}
```

The `model.Allowed` block (identity without the permission) keeps `StatusForbidden`. `server/go.mod`:
`replace webtyp.com/router => ../router`.

## Stage 3 — `cloudflare`: the edge

`edge/edge.go`, in `gate`:

```go
	if ctx.UserID() == "" {
		if info.Access == model.AccessAuthenticated {
			return 401, "anonymous caller on a route that requires an identity"
		}
		return 401, "anonymous caller on a route requiring " + string(info.Resource)
	}
```

and in the doc comment above `gate`, the sentence that lists the statuses says «no identity → 401». The caller of
`gate` (`edge.go:638`) sets the step-up challenge on **every** 401; it must set it only for a single-factor caller:

```go
		if why == whySingleFactor {
			ctx.SetHeader(router.HeaderWWWAuthenticate, router.ChallengeMFARequired)
		}
```

(replacing `if status == 401 {` at line 638; the body of the `if` is unchanged). `cloudflare/go.mod`: `replace webtyp.com/router => ../router`.

## Stage 4 — `layout`: the three screens that read 403

`apiexplorer/try.go:155`, `apiexplorer/source.go:58`, `schemaview/source.go:52`: `if resp.Status == 403 {` →
`if resp.Status == 401 || resp.Status == 403 {` (a signed-out person sees the same «you need permission» text as
today). No other change.

## Stage 5 — `auth`: the story

`stories/h_access_04_deactivated_signed_out.go:30`:
`person.ExpectStatus(g.SignedInRead, http.StatusUnauthorized) // their open session no longer identifies them`.
`h_access_03_no_role.go` (a person with no role) **stays 403**.

## Stage 6 — `dbsync`: prove the write waits

`dbsync/tests/go.mod`: `replace webtyp.com/router => ../../router` (the mock router answers 401 now). New
`dbsync/tests/anonymous_test.go`:

```go
package tests

import "testing"

// A server that does not know who sends a write (no session, no permit) answers 401: the write waits on the device,
// it is never undone nor sent to the tray.
func TestAnonymousAnswerKeepsTheWrite(t *testing.T) {
	s := newServer(t)
	d := open(t, s)
	s.stop()
	s.noAuth = true
	s.start()
	n := d.create("dolor")
	eventually(t, d, "the server was asked", func() bool { return s.count(pathCreateNote) > 0 })
	if st := d.c.Status(); st.Rejected != 0 || st.Pending != 1 {
		t.Fatalf("status = %+v, want 1 pending and nothing refused", st)
	}
	if _, ok := d.note(n.Id); !ok {
		t.Fatal("the write was undone on the device")
	}
}
```

Row at the end of `dbsync/docs/TESTS.md`:
`| [TestAnonymousAnswerKeepsTheWrite](../tests/anonymous_test.go) | a write the server cannot attribute (401) waits on the device |`

## Stage 7 — consumers whose tests assert the old status

Each of these files talks about anonymous callers and 403 (`grep -il anonym` ∩ `403|StatusForbidden`). Run `gotest`
in each repo (with `replace webtyp.com/router => …/router`, and `…/server` or `…/cloudflare` where the repo imports
them); an assertion that a caller **with no identity** gets 403 becomes 401; an assertion about an identity
**without the permission** stays 403. Change nothing else.

- `webtyp/server/httpd/report_denied_test.go`, `public_test.go`, `security_contract_test.go`, `webtyp/server/tests/assurance_test.go`
- `webtyp/cloudflare/tests/assurance_test.go`, `webtyp/router/tests/mount_test.go`, `webtyp/appkit/tests/kit_test.go`
- `veltylabs/site_content/tests/ops_test.go`, `veltylabs/iam/tests/consumer_test.go`, `veltylabs/iam/tests/access_matrix_test.go`,
  `veltylabs/misitio/tests/access_test.go`, `veltylabs/site_manager/tests/module_test.go`

`report_denied_test.go`: `reportDenied` runs only for an identity without the permission; if a case sends an
anonymous caller and expects a report, the report no longer happens (anonymous is 401 before `model.Allowed`): assert
no report for it.

## Delivery check

```bash
gotest   # in router, server, cloudflare, layout, auth, dbsync and every repo of Stage 7 ✅
grep -rn "StatusForbidden" server/httpd/adapter.go   # → only the model.Allowed block
grep -n "return 403" cloudflare/edge/edge.go          # → only the missing-permission returns
grep -n "^//go:build" dbsync/tests/anonymous_test.go  # → empty: a test file never carries a tag
```
