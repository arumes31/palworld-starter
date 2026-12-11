package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestInlineScriptsNeedNonce(t *testing.T) {
	srv := newTestServer(t)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	csp := rr.Header().Get("Content-Security-Policy")
	if strings.Contains(strings.SplitN(csp, "style-src", 2)[0], "unsafe-inline") {
		t.Fatalf("script-src still allows unsafe-inline: %s", csp)
	}
	m := regexp.MustCompile(`'nonce-([0-9a-f]{32})'`).FindStringSubmatch(csp)
	if m == nil {
		t.Fatalf("page CSP has no nonce: %s", csp)
	}
	if !strings.Contains(rr.Body.String(), `<script nonce="`+m[1]+`">`) {
		t.Error("inline script does not carry the CSP nonce")
	}
	if strings.Contains(rr.Body.String(), "fonts.googleapis.com") {
		t.Error("page still loads fonts from a third party")
	}

	// Non-template responses allow no inline script at all.
	rr = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if csp := rr.Header().Get("Content-Security-Policy"); strings.Contains(csp, "nonce-") || !strings.Contains(csp, "script-src 'self';") {
		t.Errorf("JSON endpoint CSP = %q", csp)
	}
}

func TestHSTSOnlyOverHTTPS(t *testing.T) {
	srv := newTestServer(t)
	for proto, want := range map[string]bool{"": false, "https": true} {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		if proto != "" {
			req.Header.Set("X-Forwarded-Proto", proto)
		}
		rr := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rr, req)
		if got := rr.Header().Get("Strict-Transport-Security") != ""; got != want {
			t.Errorf("proto %q: HSTS present = %v, want %v", proto, got, want)
		}
	}
}

func TestStaticDirectoryIsNotListed(t *testing.T) {
	srv := newTestServer(t)
	for path, want := range map[string]int{
		"/static/":                        http.StatusNotFound,
		"/static/fonts/":                  http.StatusNotFound,
		"/static/fonts/inter-latin.woff2": http.StatusOK,
	} {
		rr := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != want {
			t.Errorf("GET %s = %d, want %d", path, rr.Code, want)
		}
	}
}

func TestCaptchaPageIsRateLimited(t *testing.T) {
	srv := newTestServer(t)
	get := func() int {
		rr := httptest.NewRecorder()
		srv.Routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/captcha", nil))
		return rr.Code
	}
	for i := 0; i < 60; i++ {
		if code := get(); code != http.StatusOK {
			t.Fatalf("captcha page %d = %d, want 200", i+1, code)
		}
	}
	get() // the 61st request trips the lockout
	if code := get(); code != http.StatusTooManyRequests {
		t.Errorf("captcha page after flood = %d, want 429", code)
	}
}

// The dashboard banner must come from the session, never from the URL.
func TestAdminBannerIgnoresQueryString(t *testing.T) {
	srv, _ := newAdminServer(t, "secret-long-enough")
	cookie := adminCookie(t, srv.admin, "secret-long-enough", "tok")

	req := httptest.NewRequest(http.MethodGet, "/admin?err=PLANTED&msg=PLANTED", nil)
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || strings.Contains(rr.Body.String(), "PLANTED") {
		t.Fatalf("dashboard = %d, reflects query text: %v", rr.Code, strings.Contains(rr.Body.String(), "PLANTED"))
	}

	// A real action result is flashed once through the session cookie.
	form := url.Values{"csrf_token": {"tok"}, "srv": {"alpha"}, "action": {"nope"}}
	req = httptest.NewRequest(http.MethodPost, "/admin/action", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookie)
	rr = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if loc := rr.Header().Get("Location"); loc != "/admin" {
		t.Fatalf("action redirect = %q, want /admin", loc)
	}
	flashed := rr.Result().Cookies()[0]

	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.AddCookie(flashed)
	rr = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)
	if !strings.Contains(rr.Body.String(), "unknown action") {
		t.Error("flashed error not shown on the dashboard")
	}
	if sd, err := sessionFromCookie(rr.Result().Cookies()[0]); err != nil || sd.AdminFlash != "" {
		t.Errorf("flash not cleared after display: %+v %v", sd, err)
	}
}
