package users

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/your-org/api-boilerplate/internal/platform/web"
)

type PageHandler struct {
	service  *Service
	renderer *web.Renderer
}

type homePageData struct {
	Users []User
	Error string
}

func NewPageHandler(service *Service, renderer *web.Renderer) *PageHandler {
	return &PageHandler{service: service, renderer: renderer}
}

func RegisterPageRoutes(r chi.Router, h *PageHandler) {
	r.Get("/", h.Home)
	r.Post("/users", h.Create)
}

func (h *PageHandler) Home(w http.ResponseWriter, r *http.Request) {
	h.renderHome(w, r, http.StatusOK, "")
}

func (h *PageHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.renderHome(w, r, http.StatusBadRequest, "invalid form submission")
		return
	}

	req := CreateUserRequest{
		Email: r.PostFormValue("email"),
		Name:  r.PostFormValue("name"),
	}
	if req.Email == "" || req.Name == "" {
		h.renderHome(w, r, http.StatusBadRequest, "email and name are required")
		return
	}
	if _, err := h.service.Create(r.Context(), req); err != nil {
		h.renderHome(w, r, http.StatusInternalServerError, "could not create user")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *PageHandler) renderHome(w http.ResponseWriter, r *http.Request, status int, message string) {
	users, err := h.service.List(r.Context())
	if err != nil && message == "" {
		message = "could not load users"
	}
	if err := h.renderer.Render(w, status, "home.gohtml", homePageData{Users: users, Error: message}); err != nil {
		http.Error(w, "template rendering error", http.StatusInternalServerError)
	}
}
