package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/jurabek/kvmd/internal/templates"
)

type templateLister interface {
	GetDefaultTemplates() []templates.OSTemplate
	GetTemplateByID(id string) (*templates.OSTemplate, error)
}

type templateProvider struct{}

func (t *templateProvider) GetDefaultTemplates() []templates.OSTemplate {
	return templates.GetDefaultTemplates()
}

func (t *templateProvider) GetTemplateByID(id string) (*templates.OSTemplate, error) {
	return templates.GetTemplateByID(id)
}

func newTemplateProvider() templateLister {
	return &templateProvider{}
}

type TemplateHandler struct {
	templates templateLister
}

func AddTemplatesRoute(mux *http.ServeMux) {
	h := &TemplateHandler{
		templates: newTemplateProvider(),
	}
	mux.HandleFunc("GET /api/templates", h.listTemplates)
}

func (h *TemplateHandler) listTemplates(w http.ResponseWriter, r *http.Request) {
	templatesList := h.templates.GetDefaultTemplates()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(templatesList); err != nil {
		slog.Error("encode templates failed", slog.String("error", err.Error()))
	}
}
