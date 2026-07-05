// views_test.go: unit tests for template parsing and rendering.
package views_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/models"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

func TestRenderLoginPage(t *testing.T) {
	r, err := views.New()
	if err != nil {
		t.Fatalf("views.New: %v", err)
	}
	var buf bytes.Buffer
	if err := r.Render(&buf, "login.html", views.PageData{Title: "Log in"}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		`id="login-form"`,
		`id="verify-form"`,
		`https://cdn.tailwindcss.com`,
		`<title>Log in`,
		`/static/js/app.js`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("login page missing %q", want)
		}
	}
}

func TestRenderShowsUserInNav(t *testing.T) {
	r, err := views.New()
	if err != nil {
		t.Fatalf("views.New: %v", err)
	}
	var buf bytes.Buffer
	user := &models.User{Email: "me@example.com"}
	if err := r.Render(&buf, "dashboard.html", views.PageData{Title: "Dashboard", User: user}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(buf.String(), "me@example.com") {
		t.Error("dashboard should show the logged-in user's email")
	}
	if !strings.Contains(buf.String(), `action="/logout"`) {
		t.Error("nav should show logout form when user is set")
	}
}

func TestRenderUnknownPageErrors(t *testing.T) {
	r, err := views.New()
	if err != nil {
		t.Fatalf("views.New: %v", err)
	}
	if err := r.Render(io.Discard, "missing.html", views.PageData{}); err == nil {
		t.Error("rendering an unknown page must return an error")
	}
}

func TestStaticFSServesAppJS(t *testing.T) {
	f, err := views.StaticFS().Open("js/app.js")
	if err != nil {
		t.Fatalf("open js/app.js from StaticFS: %v", err)
	}
	_ = f.Close()
}
