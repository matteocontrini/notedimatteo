package server

import (
	"net/http"
	"strings"

	"github.com/matteocontrini/notedimatteo/internal/db"
	"github.com/matteocontrini/notedimatteo/internal/urls"
	"github.com/matteocontrini/notedimatteo/internal/views"
)

// maxQueryLength is the longest query searched, in bytes. Longer ones make
// search slow, and then too big for a regexp.
const maxQueryLength = 1000

func (s *Server) search(w http.ResponseWriter, r *http.Request) error {
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	var items []views.PostItem
	var count int
	var pagination views.Pagination
	meta := views.Meta{Title: "Cerca in Note di Matteo"}
	if query != "" && len(query) <= maxQueryLength {
		filter := db.PostFilter{Search: query}
		var err error
		if count, err = s.store.CountPosts(r.Context(), filter); err != nil {
			return err
		}
		if items, pagination, err = s.paginatedPosts(r, urls.Search(query), filter, count); err != nil {
			return err
		}
		meta.Title = `Risultati per "` + query + `"`
	}

	page, err := s.newSidebarPage(r, meta)
	if err != nil {
		return err
	}
	return s.render(w, r, http.StatusOK, views.Search(page, query, items, count, pagination))
}
