package handler

import (
	"net/http"

	"commentmod/internal/model"
	"commentmod/pkg/httpx"
)

func (s *Server) registerCommentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/comments", s.createComment)
	mux.HandleFunc("GET /api/comments", s.listComments)
	mux.HandleFunc("GET /api/comments/{id}", s.getComment)
	mux.HandleFunc("POST /api/comments/{id}/review", s.reviewComment)
	mux.HandleFunc("POST /api/comments/batch-review", s.batchReviewComments)
	mux.HandleFunc("DELETE /api/comments/{id}", s.deleteComment)
	mux.HandleFunc("GET /api/comments/{id}/replies", s.listReplies)
}

type commentRequest struct {
	ContentID string `json:"content_id"`
	ParentID  string `json:"parent_id"`
	AuthorID  string `json:"author_id"`
	Body      string `json:"body"`
}

func (s *Server) createComment(w http.ResponseWriter, r *http.Request) {
	var req commentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateComment(model.Comment{
		ContentID: req.ContentID,
		ParentID:  req.ParentID,
		AuthorID:  req.AuthorID,
		Body:      req.Body,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listComments(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CommentFilter{
		ContentID: r.URL.Query().Get("content_id"),
		Status:    r.URL.Query().Get("status"),
		AuthorID:  r.URL.Query().Get("author_id"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListComments(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getComment(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetComment(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type reviewRequest struct {
	ReviewerID string `json:"reviewer_id"`
	Action     string `json:"action"`
	Reason     string `json:"reason"`
}

func (s *Server) reviewComment(w http.ResponseWriter, r *http.Request) {
	var req reviewRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.ReviewComment(r.PathValue("id"), req.ReviewerID, req.Action, req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type batchReviewRequest struct {
	IDs        []string `json:"ids"`
	ReviewerID string   `json:"reviewer_id"`
	Action     string   `json:"action"`
	Reason     string   `json:"reason"`
}

func (s *Server) batchReviewComments(w http.ResponseWriter, r *http.Request) {
	var req batchReviewRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	success, failed, err := s.svc.BatchReview(req.IDs, req.ReviewerID, req.Action, req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"success": success, "failed": failed})
}

func (s *Server) deleteComment(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteComment(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listReplies(w http.ResponseWriter, r *http.Request) {
	replies, err := s.svc.ListReplies(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, replies)
}
