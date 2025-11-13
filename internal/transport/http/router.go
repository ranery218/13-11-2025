package transporthttp

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(linkHandler *LinkHandler) http.Handler {
	r := chi.NewRouter()

	r.Route("/links", func(r chi.Router) {
		r.Post("/statuses", linkHandler.Create)
		r.Post("/list", linkHandler.Get)
	})
	
	return r
}