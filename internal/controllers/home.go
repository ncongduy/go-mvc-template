// home.go: public home page and the session-protected dashboard.
package controllers

import (
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/middleware"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

// HomeController serves the content pages.
type HomeController struct {
	Renderer *views.Renderer
}

// Index renders the public home page.
func (c *HomeController) Index(w http.ResponseWriter, r *http.Request) {
	data := views.PageData{Title: "Home", User: middleware.UserFrom(r.Context())}
	if err := c.Renderer.Render(w, "home.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// Dashboard renders the protected dashboard (RequireAuth guarantees a user).
func (c *HomeController) Dashboard(w http.ResponseWriter, r *http.Request) {
	data := views.PageData{Title: "Dashboard", User: middleware.UserFrom(r.Context())}
	if err := c.Renderer.Render(w, "dashboard.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
