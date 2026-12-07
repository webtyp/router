// Package backend holds what only a server or an edge transport offers: cookies. A browser never reaches it
// (BUILD_DESTINATIONS D34), so router.Context stays the same on every side and only a handler that sets or reads a
// cookie asks for it:
//
//	cookies, ok := ctx.(backend.Cookies)
//	if !ok {
//		router.WriteError(ctx, backend.ErrNoCookies)
//		return
//	}
//	cookies.SetCookie(backend.Cookie{Name: "sid", Value: id, Path: "/", HttpOnly: true, Secure: true, SameSite: backend.SameSiteStrict})
package backend

// Cookies is the capability of a transport that keeps cookies: server/httpd and cloudflare/edge implement it,
// router/backend/mock implements it for tests. An in-process caller (the crud loopback) does not.
type Cookies interface {
	SetCookie(c Cookie)                // writes a cookie to the response
	Cookie(name string) (Cookie, bool) // reads a cookie from the request; ok=false if not found
}

// Cookie is an HTTP cookie without net/http: each transport maps it to its own (net/http.Cookie on a server,
// a Set-Cookie header on the edge).
type Cookie struct {
	Name     string   // e.g. "session_id", "user_pref"
	Value    string   // e.g. "abc123xyz789"
	Path     string   // e.g. "/", "/api"; omit for "/"
	Domain   string   // e.g. "example.com"; omit for current domain
	MaxAge   int      // >0 seconds; 0 = session; <0 = delete now
	Secure   bool     // true = HTTPS only
	HttpOnly bool     // true = no JavaScript access
	SameSite SameSite // SameSiteLax, SameSiteStrict, SameSiteNone
}

// SameSite types the SameSite policy — illegal state not representable (not a string).
type SameSite int

const (
	SameSiteDefault SameSite = iota // browser default behavior
	SameSiteLax                     // cross-site requests send cookie (default modern behavior)
	SameSiteStrict                  // never send cookie cross-site
	SameSiteNone                    // send cookie in all contexts (requires Secure=true)
)

type cookiesError string

func (e cookiesError) Error() string { return string(e) }

// ErrNoCookies is what a handler answers when its transport keeps no cookies (a wiring mistake: 500).
const ErrNoCookies cookiesError = "router: this transport keeps no cookies; serve the route with server/httpd or cloudflare/edge"
