package httptransport

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/s95run/cup/internal/repository"
)

func (s *Server) handleCalendar(w http.ResponseWriter, r *http.Request) {
	if !s.ready(w) {
		return
	}
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var input *repository.ScheduleInput
	if r.Method != http.MethodGet {
		input = &repository.ScheduleInput{}
		if !decode(w, r, input) {
			return
		}
	}
	result, err := s.store.Calendar(r.Context(), id, input, s.cup.Deadline, r.Method == http.MethodPut)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, result)
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	if !s.ready(w) {
		return
	}
	q := r.URL.Query()
	size, _ := strconv.Atoi(q.Get("size"))
	if size != 50 && size != 100 {
		size = 25
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 || page > 1000000 {
		page = 1
	}
	var id int64
	if raw := chi.URLParam(r, "id"); raw != "" {
		id, _ = strconv.ParseInt(raw, 10, 64)
		if id <= 0 {
			http.Error(w, "Некорректный этап", http.StatusBadRequest)
			return
		}
	}
	data, err := s.store.AdminPage(r.Context(), repository.AdminFilter{Stage: id, Limit: size, Offset: (page - 1) * size,
		Search: q.Get("q"), Home: q.Get("home"), Protocol: strings.HasSuffix(r.URL.Path, "/protocol")})
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, data)
}

func (s *Server) stageVisible(w http.ResponseWriter, r *http.Request, id int64) bool {
	ok, err := s.store.StagePublished(r.Context(), id)
	if err != nil || !ok {
		http.NotFound(w, r)
		return false
	}
	return true
}
