//go:build integration

// http_test.go: end-to-end HTTP tests over the wired app (real DB + Mailpit, httptest server).
package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/app"
	"github.com/ncongduy/go-mvc-template/internal/config"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	testDB(t) // truncate tables
	cfg := config.Load()
	cfg.DatabaseURL = testDatabaseURL()
	handler, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func postJSON(t *testing.T, client *http.Client, url string, payload any) *http.Response {
	t.Helper()
	body, _ := json.Marshal(payload)
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func TestFullLoginFlowOverHTTP(t *testing.T) {
	srv := newTestServer(t)
	clearMailbox(t)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	email := "flow@example.com"

	// 1. request a code
	resp := postJSON(t, client, srv.URL+"/api/login", map[string]string{"email": email})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/login status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. read the code from Mailpit and verify it
	code := waitForOTP(t, email)
	resp = postJSON(t, client, srv.URL+"/api/verify", map[string]string{"email": email, "code": code})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/verify status = %d, want 200", resp.StatusCode)
	}
	var verify struct {
		Redirect string `json:"redirect"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&verify); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	resp.Body.Close()
	if verify.Redirect != "/dashboard" {
		t.Errorf("redirect = %q, want /dashboard", verify.Redirect)
	}

	// 3. session cookie grants access to the dashboard
	resp, err := client.Get(srv.URL + "/dashboard")
	if err != nil {
		t.Fatalf("GET /dashboard: %v", err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /dashboard status = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(string(page), email) {
		t.Error("dashboard should display the logged-in email")
	}

	// 4. logout kills the session
	resp, err = client.Post(srv.URL+"/logout", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatalf("POST /logout: %v", err)
	}
	resp.Body.Close()
	noRedirect := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err = noRedirect.Get(srv.URL + "/dashboard")
	if err != nil {
		t.Fatalf("GET /dashboard after logout: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("dashboard after logout status = %d, want 303 redirect to /login", resp.StatusCode)
	}
}

func TestDashboardRequiresLogin(t *testing.T) {
	srv := newTestServer(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(srv.URL + "/dashboard")
	if err != nil {
		t.Fatalf("GET /dashboard: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/login" {
		t.Errorf("Location = %q, want /login", loc)
	}
}

func TestVerifyWrongCodeReturns401(t *testing.T) {
	srv := newTestServer(t)
	clearMailbox(t)
	client := &http.Client{}
	email := "bad@example.com"
	resp := postJSON(t, client, srv.URL+"/api/login", map[string]string{"email": email})
	resp.Body.Close()
	code := waitForOTP(t, email)
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	resp = postJSON(t, client, srv.URL+"/api/verify", map[string]string{"email": email, "code": wrong})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Error == "" {
		t.Error(`error responses must have shape {"error": "..."}`)
	}
}

func TestLoginInvalidEmailReturns400(t *testing.T) {
	srv := newTestServer(t)
	resp := postJSON(t, &http.Client{}, srv.URL+"/api/login", map[string]string{"email": "nope"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}
