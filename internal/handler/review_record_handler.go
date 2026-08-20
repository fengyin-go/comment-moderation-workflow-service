package handler

import (
	"net/http"

	"commentmod/internal/model"
	"commentmod/pkg/httpx"
)

func (s *Server) registerReviewRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/review-records", s.listReviewRecords)
}

func (s *Server) listReviewRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ReviewRecordFilter{
		CommentID: r.URL.Query().Get("comment_id"),
		Action:    r.URL.Query().Get("action"),
	}
	items, total, err := s.svc.ListReviewRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}
