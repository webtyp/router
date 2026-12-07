package router_test

import (
	"testing"

	"webtyp.com/router"
	"webtyp.com/router/conformance"
	"webtyp.com/router/backend/mock"
)

// mockUserHeader is how this test's authentication seam learns who is calling. A real
// implementation reads a cookie or a bearer token; the shape is the same and that is the
// point — identity arrives with the request and Authn turns it into a UserID.
const mockUserHeader = "X-Mock-User"

func TestMockContextConformance(t *testing.T) {
	conformance.RunContext(t, func(m, target string, b []byte) router.Context {
		return &mock.Context{InMethod: m, InPath: target, InBody: b}
	})
}

// TestMockConformance holds the mock to the same contract the deployed implementations must
// meet. It is not ceremony: consumers across the ecosystem write their tests against this
// mock, so a mock that cannot reject would let every one of them pass while their access
// control is broken in production.
func TestMockConformance(t *testing.T)           { conformance.Run(t, mockFactory()) }
func TestMockOperationsConformance(t *testing.T) { conformance.RunOperations(t, mockFactory()) }

func mockFactory() conformance.Factory {
	return conformance.Factory{
		New: func(t *testing.T, s conformance.Setup) (router.Router, conformance.ServeFunc) {
			r := &mock.Router{}
			r.Configure(mock.Config{
				Authn: func(next router.HandlerFunc) router.HandlerFunc {
					return func(ctx router.Context) {
						if id := ctx.GetHeader(mockUserHeader); id != "" {
							ctx.SetUserID(id)
						}
						next(ctx)
					}
				},
				Authorize: s.Authorize,
			})

			serve := func(method, path string, body []byte, who conformance.Identity) conformance.Response {
				ctx := &mock.Context{InMethod: method, InPath: path, InBody: body}
				if who.UserID != "" {
					ctx.SetHeader(mockUserHeader, who.UserID)
				}
				ctx.SetAssurance(who.Assurance)
				r.Invoke(method, path, ctx)
				return conformance.Response{Status: ctx.Status, Body: ctx.ResponseBody(), Challenge: ctx.GetHeader(router.HeaderWWWAuthenticate)}
			}
			return r, serve
		},

		Verify: func(r router.Router) error { return r.(*mock.Router).Verify() },

		// The mock registers Operation under the synthetic method "OP" + path "/"+name — its own
		// implementation detail (see mock.Router.Operation's doc). ServeOp is exactly the seam that
		// lets that detail stay internal: conformance never needs to know it.
		ServeOp: func(r router.Router, op router.Operation, body []byte, who conformance.Identity) conformance.Response {
			ctx := &mock.Context{InMethod: "OP", InPath: "/" + op.String(), InBody: body}
			if who.UserID != "" {
				ctx.SetHeader(mockUserHeader, who.UserID)
			}
			ctx.SetAssurance(who.Assurance)
			r.(*mock.Router).Invoke("OP", "/"+op.String(), ctx)
			return conformance.Response{Status: ctx.Status, Body: ctx.ResponseBody(), Challenge: ctx.GetHeader(router.HeaderWWWAuthenticate)}
		},
	}
}
