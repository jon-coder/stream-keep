package httpx

import (
	"database/sql"
	"net/http"
)

func (h *Handlers) PlayerPage(w http.ResponseWriter, r *http.Request, id string) {
	v, err := h.Repo.Get(r.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	renderHTML(w, playerPageTemplate, playerPageData{Video: v})
}
