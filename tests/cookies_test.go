package router_test

import (
	"testing"

	"webtyp.com/router"
	"webtyp.com/router/backend"
	"webtyp.com/router/backend/mock"
)

// A handler asks for cookies as a capability: the transport that keeps them answers through backend.Cookies.
func TestCookies_TransportWithCookiesRoundTrips(t *testing.T) {
	var ctx router.Context = &mock.Context{}
	cookies, ok := ctx.(backend.Cookies)
	if !ok {
		t.Fatal("mock.Context must implement backend.Cookies")
	}
	cookies.SetCookie(backend.Cookie{Name: "sid", Value: "xyz", Path: "/", Secure: true, HttpOnly: true, SameSite: backend.SameSiteLax})

	got, ok := cookies.Cookie("sid")
	if !ok || got.Value != "xyz" || !got.HttpOnly || got.SameSite != backend.SameSiteLax {
		t.Fatalf("Cookie(sid) = %+v, %v; want the cookie just set", got, ok)
	}
	if _, ok := cookies.Cookie("missing"); ok {
		t.Fatal("Cookie(missing) must report ok=false")
	}
}

// A transport without cookies (an in-process caller) is not a backend.Cookies: the handler sees it and answers ErrNoCookies.
func TestCookies_TransportWithoutCookiesIsSeen(t *testing.T) {
	var ctx router.Context = &fakeContext{}
	if _, ok := ctx.(backend.Cookies); ok {
		t.Fatal("a context without cookie methods must not satisfy backend.Cookies")
	}
	if backend.ErrNoCookies.Error() == "" {
		t.Fatal("ErrNoCookies must explain itself")
	}
}
