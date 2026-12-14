package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"zazi.cool/menus/internal/auth"
)

const testBaseURL = "https://menus.example"

// fakeAuth accepts one password and one session cookie value.
type fakeAuth struct{ loginErr error }

func (f fakeAuth) Login(_ context.Context, w http.ResponseWriter, password string) error {
	if f.loginErr != nil {
		return f.loginErr
	}
	if password != "right" {
		return auth.ErrBadPassword
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "ok"})
	return nil
}

func (fakeAuth) Logout(_ context.Context, w http.ResponseWriter, _ *http.Request) error {
	http.SetCookie(w, &http.Cookie{Name: "session", MaxAge: -1})
	return nil
}

func (fakeAuth) Authenticated(r *http.Request) (bool, error) {
	c, err := r.Cookie("session")
	return err == nil && c.Value == "ok", nil
}

// testConfig is a working configuration: 10 logins per hour, 120 writes per minute.
func testConfig() Config {
	return Config{
		Store: fakeStore{fakeIngredients: newFakeIngredients()}, Auth: fakeAuth{}, Static: testStatic, Version: "abc1234",
		BaseURL: testBaseURL, LoginLimit: 10, WriteLimit: 120, ShortcutName: "Courses zazi",
	}
}

func newTestHandler(loginLimit int) http.Handler {
	cfg := testConfig()
	cfg.LoginLimit = loginLimit
	return NewHandler(cfg)
}

// send sends a request with the given method, JSON body (none when empty) and headers.
func send(h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func postJSON(h http.Handler, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, path, body, headers)
}

func postLogin(h http.Handler, password string, headers map[string]string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(loginRequest{Password: password})
	return postJSON(h, "/api/login", string(body), headers)
}

func withSession(req *http.Request) *http.Request {
	req.AddCookie(&http.Cookie{Name: "session", Value: "ok"})
	return req
}

// errorCode returns the "error" field of a JSON error response.
func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json (body %q)", ct, rec.Body.String())
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q is not a JSON error: %v", rec.Body.String(), err)
	}
	if body.Message == "" {
		t.Error("error without a message")
	}
	return body.Error
}

// CA14: without a session every /api/ URL but the login is a JSON 401, known or not,
// whatever the method. The logout stays open: it only clears a stale cookie.
func TestCA14APIRequiresSession(t *testing.T) {
	tests := []struct{ method, path, body string }{
		{http.MethodGet, "/api/session", ""},
		{http.MethodGet, "/api/xyz", ""},
		{http.MethodPost, "/api/xyz", `{}`},
		{http.MethodGet, "/api/recipes", ""},
		{http.MethodPost, "/api/recipes", `{"title":"Curry"}`},
		{http.MethodPut, "/api/recipes/1", `{"title":"Curry"}`},
		{http.MethodDelete, "/api/recipes/1", ""},
		{http.MethodPost, "/api/selection/recipes", `{"recipeId":1,"servings":2}`},
	}
	h := newTestHandler(10)
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := send(h, tt.method, tt.path, tt.body, nil)
			if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthorized" {
				t.Errorf("without session: %d %q, want 401 unauthorized", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestSession(t *testing.T) {
	h := newTestHandler(10)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, withSession(httptest.NewRequest(http.MethodGet, "/api/session", nil)))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"authenticated":true}` {
		t.Errorf("GET /api/session = %d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, withSession(httptest.NewRequest(http.MethodGet, "/api/xyz", nil)))
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Errorf("GET /api/xyz with session = %d %q, want 404 not_found", rec.Code, rec.Body.String())
	}
}

func TestLogin(t *testing.T) {
	h := newTestHandler(10)

	rec := postLogin(h, "wrong", nil)
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "bad_password" {
		t.Errorf("wrong password = %d %q, want 401 bad_password", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("cookie set after a failed login")
	}

	rec = postLogin(h, "right", nil)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("right password = %d %q, want 204 without body", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 1 {
		t.Error("no session cookie after login")
	}
}

func TestLoginInvalidBody(t *testing.T) {
	h := newTestHandler(10)
	if rec := postJSON(h, "/api/login", "{not json", nil); rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_json" {
		t.Errorf("invalid JSON = %d %q, want 400 invalid_json", rec.Code, rec.Body.String())
	}
}

// NF4: a JSON body may weigh 64 KiB, not one byte more.
func TestBodyLimit(t *testing.T) {
	h := newTestHandler(10)
	// bodyOf returns a valid login body of exactly n bytes.
	bodyOf := func(n int) string {
		const wrapper = `{"password":""}`
		return `{"password":"` + strings.Repeat("a", n-len(wrapper)) + `"}`
	}
	if rec := postJSON(h, "/api/login", bodyOf(maxBody), nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("64 KiB body = %d %q, want 401 (read, wrong password)", rec.Code, rec.Body.String())
	}
	rec := postJSON(h, "/api/login", bodyOf(maxBody+1), nil)
	if rec.Code != http.StatusRequestEntityTooLarge || errorCode(t, rec) != "too_large" {
		t.Errorf("64 KiB + 1 body = %d %q, want 413 too_large", rec.Code, rec.Body.String())
	}
}

// The API reads JSON only.
func TestLoginRequiresJSON(t *testing.T) {
	h := newTestHandler(10)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader("password=right"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType || errorCode(t, rec) != "unsupported_media_type" {
		t.Errorf("form body = %d %q, want 415", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("cookie set for a rejected request")
	}

	// A charset parameter is fine.
	rec = postJSON(h, "/api/login", `{"password":"right"}`, map[string]string{"Content-Type": "application/json; charset=utf-8"})
	if rec.Code != http.StatusNoContent {
		t.Errorf("json with charset = %d, want 204", rec.Code)
	}
}

func TestLoginInternalError(t *testing.T) {
	cfg := testConfig()
	cfg.Auth = fakeAuth{loginErr: errors.New("db down")}
	h := NewHandler(cfg)
	rec := postLogin(h, "right", nil)
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
		t.Errorf("status = %d %q, want 500 internal", rec.Code, rec.Body.String())
	}
}

func TestLogout(t *testing.T) {
	h := newTestHandler(10)
	rec := postJSON(h, "/api/logout", "", nil)
	if rec.Code != http.StatusNoContent {
		t.Errorf("logout = %d, want 204", rec.Code)
	}
	if cs := rec.Result().Cookies(); len(cs) != 1 || cs[0].MaxAge >= 0 {
		t.Errorf("cookie not cleared: %+v", cs)
	}
}

// CA14: the 11th attempt from one IP in the hour is 429, even with the right password.
func TestCA14LoginRateLimit(t *testing.T) {
	h := newTestHandler(10)
	for i := 1; i <= 10; i++ {
		if rec := postLogin(h, "wrong", nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d, want 401", i, rec.Code)
		}
	}
	rec := postLogin(h, "right", nil)
	if rec.Code != http.StatusTooManyRequests || errorCode(t, rec) != "too_many_attempts" {
		t.Errorf("11th attempt = %d %q, want 429", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("cookie set while rate limited")
	}
}

func TestLoginRateLimitPerIP(t *testing.T) {
	cfg := testConfig()
	cfg.LoginLimit, cfg.TrustProxy = 1, true
	h := NewHandler(cfg)
	a := map[string]string{"X-Forwarded-For": "1.1.1.1"}
	b := map[string]string{"X-Forwarded-For": "9.9.9.9, 2.2.2.2"}
	postLogin(h, "wrong", a)
	if rec := postLogin(h, "right", a); rec.Code != http.StatusTooManyRequests {
		t.Errorf("same IP = %d, want 429", rec.Code)
	}
	if rec := postLogin(h, "right", b); rec.Code != http.StatusNoContent {
		t.Errorf("other IP = %d, want 204", rec.Code)
	}
}

// CA14: cross-site unsafe requests are refused.
func TestCA14CSRF(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"foreign origin", map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		{"sibling subdomain", map[string]string{"Origin": "https://other.menus.example"}, http.StatusForbidden},
		{"cross-site fetch", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"null origin", map[string]string{"Origin": "null"}, http.StatusForbidden},
		{"same origin", map[string]string{"Origin": testBaseURL, "Sec-Fetch-Site": "same-origin"}, http.StatusNoContent},
		{"no headers", nil, http.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postLogin(newTestHandler(10), "right", tt.headers)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if tt.want == http.StatusForbidden {
				if errorCode(t, rec) != "forbidden" {
					t.Errorf("body = %q, want a forbidden error", rec.Body.String())
				}
				if len(rec.Result().Cookies()) != 0 {
					t.Error("cookie set for a refused request")
				}
			}
		})
	}
	rec := postJSON(newTestHandler(10), "/api/logout", "", map[string]string{"Origin": "https://evil.example"})
	if rec.Code != http.StatusForbidden {
		t.Errorf("cross-origin logout = %d, want 403", rec.Code)
	}
}

// NF1: the CSP of habits, plus blob: images for the photo being cropped (T10), on the
// page as on the API.
func TestSecurityHeaders(t *testing.T) {
	const wantCSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; " +
		"font-src 'self'; connect-src 'self'; manifest-src 'self'; base-uri 'none'; " +
		"form-action 'self'; frame-ancestors 'none'"
	for _, path := range []string{"/login", "/", "/healthz", "/api/session"} {
		rec := get(t, newTestHandler(10), http.MethodGet, path)
		want := map[string]string{
			"Content-Security-Policy":   wantCSP,
			"X-Content-Type-Options":    "nosniff",
			"X-Robots-Tag":              "noindex",
			"Strict-Transport-Security": "max-age=31536000",
		}
		for k, v := range want {
			if got := rec.Header().Get(k); got != v {
				t.Errorf("%s %s = %q, want %q", path, k, got, v)
			}
		}
	}
	if got := get(t, newTestHandler(10), http.MethodGet, "/api/session").Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("API Cache-Control = %q, want no-store", got)
	}
	// No HSTS over plain HTTP (local development).
	cfg := testConfig()
	cfg.BaseURL = "http://localhost:8080"
	h := NewHandler(cfg)
	if got := get(t, h, http.MethodGet, "/login").Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS over http = %q, want none", got)
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.1:5555"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 3.3.3.3")
	if got := clientIP(r, false); got != "10.0.0.1" {
		t.Errorf("untrusted proxy: %q, want 10.0.0.1", got)
	}
	if got := clientIP(r, true); got != "3.3.3.3" {
		t.Errorf("trusted proxy: %q, want 3.3.3.3", got)
	}
}

// RATE_LIMIT_WRITES: past the budget of the minute, writes get 429; reads and logins
// are not counted, and another IP has its own budget.
func TestWriteRateLimit(t *testing.T) {
	cfg := testConfig()
	cfg.WriteLimit, cfg.TrustProxy = 3, true
	h := NewHandler(cfg)
	a := map[string]string{"X-Forwarded-For": "1.1.1.1"}
	b := map[string]string{"X-Forwarded-For": "2.2.2.2"}

	for i := 1; i <= cfg.WriteLimit; i++ {
		// Reads and logins in between do not use the write budget.
		send(h, http.MethodGet, "/api/session", "", a)
		postLogin(h, "wrong", a)
		if rec := send(h, http.MethodPost, "/api/xyz", `{}`, a); rec.Code != http.StatusUnauthorized {
			t.Fatalf("write %d = %d, want 401 (allowed, no session)", i, rec.Code)
		}
	}
	rec := send(h, http.MethodPut, "/api/xyz", `{}`, a)
	if rec.Code != http.StatusTooManyRequests || errorCode(t, rec) != "too_many_requests" {
		t.Errorf("write %d = %d %q, want 429 too_many_requests", cfg.WriteLimit+1, rec.Code, rec.Body.String())
	}
	if rec := send(h, http.MethodGet, "/api/session", "", a); rec.Code != http.StatusUnauthorized {
		t.Errorf("read after the limit = %d, want 401 (not limited)", rec.Code)
	}
	if rec := postLogin(h, "right", a); rec.Code != http.StatusNoContent {
		t.Errorf("login after the write limit = %d, want 204 (own limiter)", rec.Code)
	}
	if rec := send(h, http.MethodPost, "/api/xyz", `{}`, b); rec.Code != http.StatusUnauthorized {
		t.Errorf("write from another IP = %d, want 401 (allowed)", rec.Code)
	}
}
