// Package security is the response security policy shared by both traffic
// implementations: webtyp.com/server/httpd (the origin) and
// webtyp.com/cloudflare/edge (the Worker at the edge). If the policy lived in
// one of them, the other would serve without it — the same application
// hardened in development and bare in production.
//
// The policy's entire surface is router.Middleware over router.Context, so it
// is reachable by both with no new repository and no new dependency.
//
// This package is imported by the edge Worker, which is compiled to WASM. It
// uses webtyp.com/fmt rather than the standard string/number/error packages,
// matching the rest of the WASM-reachable tree, and never touches the standard
// network stack.
package security

import (
	"webtyp.com/fmt"
	"webtyp.com/router"
	"webtyp.com/securityevent"
)

// Response header names emitted by the policy.
const (
	HeaderContentSecurityPolicy   = "Content-Security-Policy"
	HeaderReportingEndpoints      = "Reporting-Endpoints"
	HeaderXContentTypeOptions     = "X-Content-Type-Options"
	HeaderReferrerPolicy          = "Referrer-Policy"
	HeaderPermissionsPolicy       = "Permissions-Policy"
	HeaderStrictTransportSecurity = "Strict-Transport-Security"
	HeaderXFrameOptions           = "X-Frame-Options"
	HeaderCrossOriginOpener       = "Cross-Origin-Opener-Policy"
	HeaderCrossOriginEmbedder     = "Cross-Origin-Embedder-Policy"
)

// DefaultContentSecurityPolicy is the hardened Content-Security-Policy.
//
// 'wasm-unsafe-eval' is mandatory and permanent: this framework compiles Go to
// WebAssembly, and instantiating a WASM module requires it. It is NOT
// 'unsafe-eval' and does not enable JavaScript eval().
const DefaultContentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'wasm-unsafe-eval'; " +
	"style-src 'self'; " +
	"img-src 'self' data:; " +
	"connect-src 'self'; " +
	"font-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'none'; " +
	"form-action 'self'; " +
	"frame-ancestors 'none'; " +
	"require-trusted-types-for 'script'"

// Remaining default header values, taken verbatim from the reviewed per-app
// policy this package replaces.
const (
	DefaultXContentTypeOptions = "nosniff"
	DefaultReferrerPolicy      = "strict-origin-when-cross-origin"
	DefaultPermissionsPolicy   = "camera=(), microphone=(), geolocation=(), payment=()"
	// cameraPermissionsPolicy is DefaultPermissionsPolicy with the camera opened to the app's own pages only
	// (AllowCamera): never to a frame of another origin, and the browser still asks the person.
	cameraPermissionsPolicy        = "camera=(self), microphone=(), geolocation=(), payment=()"
	DefaultStrictTransportSecurity = "max-age=63072000; includeSubDomains"
	DefaultXFrameOptions           = "DENY"
	CrossOriginOpenerSameOrigin    = "same-origin"
	CrossOriginEmbedderRequireCorp = "require-corp"
)

// CSP directive names and base sources. The zero value of Policy rebuilds
// DefaultContentSecurityPolicy from exactly these pieces.
const (
	directiveDefaultSrc          = "default-src"
	directiveScriptSrc           = "script-src"
	directiveStyleSrc            = "style-src"
	directiveImgSrc              = "img-src"
	directiveConnectSrc          = "connect-src"
	directiveFontSrc             = "font-src"
	directiveObjectSrc           = "object-src"
	directiveBaseURI             = "base-uri"
	directiveFormAction          = "form-action"
	directiveFrameAncestors      = "frame-ancestors"
	directiveRequireTrustedTypes = "require-trusted-types-for"
	directiveWorkerSrc           = "worker-src"
	directiveFrameSrc            = "frame-src"
	directiveMediaSrc            = "media-src"
	directiveReportTo            = "report-to"
)

const (
	sourceSelf          = "'self'"
	sourceBlob          = "blob:"
	sourceNone          = "'none'"
	sourceStrictDynamic = "'strict-dynamic'"
	sourceWasmUnsafe    = "'wasm-unsafe-eval'"
	trustedTypesScript  = "'script'"
	reportGroupCSP      = "csp"
)

const (
	baseDefaultSrc = "'self'"
	baseScriptSrc  = "'self' 'wasm-unsafe-eval'"
	baseStyleSrc   = "'self'"
	baseImgSrc     = "'self' data:"
	baseConnectSrc = "'self'"
	baseFontSrc    = "'self'"
)

const (
	directiveSeparator = "; "
	sourceSeparator    = " "
)

// frameOptionsSameOrigin is emitted as X-Frame-Options once frame ancestors
// are allowed: the deny-all default lifted on both headers together, so the
// two never disagree with the stricter one silently winning.
const frameOptionsSameOrigin = "SAMEORIGIN"

// forwardedProtoHeader carries the request scheme through proxies and the
// edge: Strict-Transport-Security is emitted only when it says https.
// Sending it over plain HTTP is meaningless and misleading.
const forwardedProtoHeader = "X-Forwarded-Proto"
const forwardedProtoHTTPS = "https"

// Policy is the response security policy. The ZERO VALUE is the hardened
// policy: every header emitted, every directive at its strictest.
//
// Every method ADDS an allowance to one directive. No method removes a
// directive, and none disables a header: a response with no security headers
// is not representable through this type.
//
// Policy is a value type and every method returns a new Policy, so a partially
// built policy cannot be mutated from elsewhere.
type Policy struct {
	images              []string
	connections         []string
	styles              []string
	scripts             []string
	scriptHashes        []string
	fonts               []string
	frameAncestors      []string
	reportEndpoint      string
	reporter            securityevent.Reporter
	hasReporter         bool
	maxRequestBytes     int64
	blobWorkers         bool
	blobMedia           bool
	camera              bool
	crossOriginIsolated bool
}

// AllowImages adds origins to the img-src directive, beside 'self' and data:.
func (p Policy) AllowImages(origins ...string) Policy {
	p.images = append(append([]string(nil), p.images...), origins...)
	return p
}

// AllowConnections adds origins to the connect-src directive, beside 'self'.
func (p Policy) AllowConnections(origins ...string) Policy {
	p.connections = append(append([]string(nil), p.connections...), origins...)
	return p
}

// AllowStyles adds origins to the style-src directive, beside 'self'.
func (p Policy) AllowStyles(origins ...string) Policy {
	p.styles = append(append([]string(nil), p.styles...), origins...)
	return p
}

// AllowScripts adds origins to the script-src directive, beside 'self' and
// 'wasm-unsafe-eval'.
func (p Policy) AllowScripts(origins ...string) Policy {
	p.scripts = append(append([]string(nil), p.scripts...), origins...)
	return p
}

// AllowFonts adds origins to the font-src directive, beside 'self'.
func (p Policy) AllowFonts(origins ...string) Policy {
	p.fonts = append(append([]string(nil), p.fonts...), origins...)
	return p
}

// AllowFrameAncestors adds origins to the frame-ancestors directive and lifts
// X-Frame-Options from DENY to SAMEORIGIN together: the two headers never
// disagree with the stricter one silently winning.
func (p Policy) AllowFrameAncestors(origins ...string) Policy {
	p.frameAncestors = append(append([]string(nil), p.frameAncestors...), origins...)
	return p
}

// ScriptHashes configures hash-based strict CSP for scripts ('sha384-...' 'strict-dynamic' 'wasm-unsafe-eval').
func (p Policy) ScriptHashes(hashes ...string) Policy {
	p.scriptHashes = append(append([]string(nil), p.scriptHashes...), hashes...)
	return p
}

// ReportEndpoint configures the Reporting-Endpoints header and CSP report-to directive.
func (p Policy) ReportEndpoint(path string) Policy {
	p.reportEndpoint = path
	return p
}

// WithReporter attaches a securityevent.Reporter so oversized requests (413) emit RequestTooLarge.
func (p Policy) WithReporter(r securityevent.Reporter) Policy {
	p.reporter = r
	p.hasReporter = true
	return p
}

// AllowBlobWorkers adds worker-src 'self' blob: for runtimes that spawn inline Blob Web Workers.
func (p Policy) AllowBlobWorkers() Policy {
	p.blobWorkers = true
	return p
}

// AllowBlobMedia allows same-origin blob: URLs in frame-src, img-src and media-src
// for packages that render or print in-memory PDFs, images or video (e.g. webtyp/print,
// components/mediaviewer). Default policy keeps blob: closed for apps that do not need it.
func (p Policy) AllowBlobMedia() Policy {
	p.blobMedia = true
	return p
}

// AllowCamera opens the camera to the app's own pages (Permissions-Policy camera=(self)) for packages that take
// photos (components/photocapture declares it, sitec writes it to csp.json). Default policy keeps the camera closed
// for apps that do not need it.
func (p Policy) AllowCamera() Policy {
	p.camera = true
	return p
}

// CrossOriginIsolated emits Cross-Origin-Opener-Policy: same-origin and
// Cross-Origin-Embedder-Policy: require-corp (required by SharedArrayBuffer / multi-threaded WASM).
func (p Policy) CrossOriginIsolated() Policy {
	p.crossOriginIsolated = true
	return p
}

// permissionsPolicy is DefaultPermissionsPolicy, with the camera open to the app's own pages after AllowCamera.
func (p Policy) permissionsPolicy() string {
	if p.camera {
		return cameraPermissionsPolicy
	}
	return DefaultPermissionsPolicy
}

// Middleware returns the policy as router middleware. Install it with r.Use()
// before any route.
func (p Policy) Middleware() router.Middleware {
	return func(next router.HandlerFunc) router.HandlerFunc {
		return func(ctx router.Context) {
			ctx.SetHeader(HeaderContentSecurityPolicy, p.contentSecurityPolicy())
			if p.reportEndpoint != "" {
				ctx.SetHeader(HeaderReportingEndpoints, reportGroupCSP+`="`+p.reportEndpoint+`"`)
			}
			ctx.SetHeader(HeaderXContentTypeOptions, DefaultXContentTypeOptions)
			ctx.SetHeader(HeaderReferrerPolicy, DefaultReferrerPolicy)
			ctx.SetHeader(HeaderPermissionsPolicy, p.permissionsPolicy())
			ctx.SetHeader(HeaderXFrameOptions, p.frameOptions())
			if p.crossOriginIsolated {
				ctx.SetHeader(HeaderCrossOriginOpener, CrossOriginOpenerSameOrigin)
				ctx.SetHeader(HeaderCrossOriginEmbedder, CrossOriginEmbedderRequireCorp)
			}
			if tlsRequest(ctx) {
				ctx.SetHeader(HeaderStrictTransportSecurity, DefaultStrictTransportSecurity)
			}
			if !p.bodyAllowed(ctx) {
				if p.hasReporter {
					_ = p.reporter.Report(securityevent.Event{
						Kind: securityevent.RequestTooLarge,
						IP:   ctx.Value(router.ContextKeyRemoteAddr),
					})
				}
				ctx.WriteStatus(statusRequestEntityTooLarge)
				return
			}
			next(ctx)
		}
	}
}

// contentSecurityPolicy renders the effective policy: the hardened default
// with every allowance added to its directive.
func (p Policy) contentSecurityPolicy() string {
	directives := []string{
		directiveDefaultSrc + sourceSeparator + baseDefaultSrc,
		directiveScriptSrc + sourceSeparator + p.scriptSrcValue(),
		directiveStyleSrc + sourceSeparator + extendSource(baseStyleSrc, p.styles),
		directiveImgSrc + sourceSeparator + p.imgSrcValue(),
		directiveConnectSrc + sourceSeparator + extendSource(baseConnectSrc, p.connections),
		directiveFontSrc + sourceSeparator + extendSource(baseFontSrc, p.fonts),
		directiveObjectSrc + sourceSeparator + sourceNone,
		directiveBaseURI + sourceSeparator + sourceNone,
		directiveFormAction + sourceSeparator + sourceSelf,
		directiveFrameAncestors + sourceSeparator + p.frameAncestorsValue(),
		directiveRequireTrustedTypes + sourceSeparator + trustedTypesScript,
	}
	if p.blobWorkers {
		directives = append(directives, directiveWorkerSrc+sourceSeparator+sourceSelf+sourceSeparator+sourceBlob)
	}
	if p.blobMedia {
		directives = append(directives,
			directiveFrameSrc+sourceSeparator+sourceSelf+sourceSeparator+sourceBlob,
			directiveMediaSrc+sourceSeparator+sourceSelf+sourceSeparator+sourceBlob,
		)
	}
	if p.reportEndpoint != "" {
		directives = append(directives, directiveReportTo+sourceSeparator+reportGroupCSP)
	}
	return fmt.JoinSlice(directives, directiveSeparator)
}

func (p Policy) scriptSrcValue() string {
	var hashes []string
	for _, h := range p.scriptHashes {
		if h == "" {
			continue
		}
		if len(h) >= 2 && h[0] == '\'' && h[len(h)-1] == '\'' {
			hashes = append(hashes, h)
		} else {
			hashes = append(hashes, "'"+h+"'")
		}
	}
	if len(hashes) == 0 {
		return extendSource(baseScriptSrc, p.scripts)
	}
	parts := append(hashes, sourceStrictDynamic, sourceWasmUnsafe)
	parts = append(parts, p.scripts...)
	return fmt.JoinSlice(parts, sourceSeparator)
}

func (p Policy) imgSrcValue() string {
	base := baseImgSrc
	if p.blobMedia {
		base += sourceSeparator + sourceBlob
	}
	return extendSource(base, p.images)
}

// extendSource appends allowances to a directive's base sources.
func extendSource(base string, extra []string) string {
	if len(extra) == 0 {
		return base
	}
	return base + sourceSeparator + fmt.JoinSlice(extra, sourceSeparator)
}

// frameAncestorsValue renders the frame-ancestors directive: 'none' stands
// alone, so any allowance replaces it with 'self' plus the origins.
func (p Policy) frameAncestorsValue() string {
	if len(p.frameAncestors) == 0 {
		return sourceNone
	}
	return sourceSelf + sourceSeparator + fmt.JoinSlice(p.frameAncestors, sourceSeparator)
}

// frameOptions tracks frame-ancestors: the deny-all default, SAMEORIGIN once
// ancestors are allowed.
func (p Policy) frameOptions() string {
	if len(p.frameAncestors) == 0 {
		return DefaultXFrameOptions
	}
	return frameOptionsSameOrigin
}

// tlsRequest reports whether the request arrived over TLS, as carried by the
// edge and the origin through the forwarded-proto header.
func tlsRequest(ctx router.Context) bool {
	return ctx.GetHeader(forwardedProtoHeader) == forwardedProtoHTTPS
}
